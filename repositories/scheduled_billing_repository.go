package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"

	"whatsapp-notification-api/models"
)

// insertBillableScheduledMessage creates the scheduled message and its
// corresponding history record, returning the history ID.
func insertBillableScheduledMessage(
	ctx context.Context,
	tx *sql.Tx,
	message *models.ScheduledMessage,
) (int64, error) {
	if message.Payload == nil || len(message.Payload) == 0 ||
		!json.Valid(message.Payload) {
		return 0, fmt.Errorf("invalid WhatsApp payload")
	}

	result, err := tx.ExecContext(
		ctx,
		`INSERT INTO scheduled_messages
		(
			whatsapp_account_id,
			recipient,
			template_name,
			language_code,
			payload,
			scheduled_at,
			status
		)
		VALUES (?, ?, ?, ?, ?, ?, 'pending')`,
		scheduledAccountID(*message),
		message.Recipient,
		message.TemplateName,
		message.LanguageCode,
		string(message.Payload),
		message.ScheduledAt.UTC(),
	)
	if err != nil {
		return 0, fmt.Errorf("failed to save scheduled message: %w", err)
	}

	scheduledID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get scheduled message ID: %w", err)
	}

	message.ID = scheduledID
	message.Status = "pending"

	historyResult, err := tx.ExecContext(
		ctx,
		`INSERT INTO message_history
		(
			whatsapp_account_id,
			recipient,
			template_name,
			language_code,
			message_type,
			delivery_mode,
			payload,
			scheduled_message_id,
			scheduled_at,
			status
		)
		VALUES (?, ?, ?, ?, 'template', 'scheduled', ?, ?, ?, 'pending')`,
		scheduledAccountID(*message),
		message.Recipient,
		message.TemplateName,
		message.LanguageCode,
		string(message.Payload),
		scheduledID,
		message.ScheduledAt.UTC(),
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create scheduled message history: %w", err)
	}

	historyID, err := historyResult.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get scheduled message history ID: %w", err)
	}

	return historyID, nil
}

// CreateBillableForMerchant creates a scheduled message and reserves its
// billing amount in the same database transaction.
func (r *ScheduledRepository) CreateBillableForMerchant(
	ctx context.Context,
	merchantID int64,
	message models.ScheduledMessage,
	amount string,
) (*models.ScheduledMessage, error) {
	if r == nil || r.DB == nil {
		return nil, fmt.Errorf("database connection is not configured")
	}
	if merchantID <= 0 {
		return nil, fmt.Errorf("invalid merchant ID")
	}

	value, err := decimal.NewFromString(strings.TrimSpace(amount))
	if err != nil || !value.IsPositive() {
		return nil, fmt.Errorf("invalid scheduled message reservation amount")
	}
	if value.Exponent() < -6 {
		return nil, fmt.Errorf("reservation amount supports a maximum of six decimal places")
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to start scheduled billing transaction: %w", err)
	}
	defer tx.Rollback()

	if err := validateScheduledAccountOwnership(
		ctx, tx, merchantID, message.WhatsAppAccountID,
	); err != nil {
		return nil, err
	}

	historyID, err := insertBillableScheduledMessage(ctx, tx, &message)
	if err != nil {
		return nil, err
	}

	reference := fmt.Sprintf("message-reservation-%d", historyID)
	description := fmt.Sprintf("Scheduled WhatsApp message reservation #%d", historyID)

	if err := reserveFundsTx(
		ctx,
		tx,
		merchantID,
		value,
		reference,
		description,
		&historyID,
	); err != nil {
		return nil, fmt.Errorf("scheduled message wallet reservation failed: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit scheduled message and reservation: %w", err)
	}

	return &message, nil
}

// CreateBulkBillableForMerchant creates all scheduled messages and reserves
// all their billing amounts in one transaction.
// If any recipient cannot be funded, the entire batch is rolled back.
func (r *ScheduledRepository) CreateBulkBillableForMerchant(
	ctx context.Context,
	merchantID int64,
	messages []models.ScheduledMessage,
	amount string,
) ([]models.ScheduledMessage, error) {
	if r == nil || r.DB == nil {
		return nil, fmt.Errorf("database connection is not configured")
	}
	if merchantID <= 0 {
		return nil, fmt.Errorf("invalid merchant ID")
	}
	if len(messages) == 0 {
		return nil, fmt.Errorf("at least one scheduled message is required")
	}

	value, err := decimal.NewFromString(strings.TrimSpace(amount))
	if err != nil || !value.IsPositive() {
		return nil, fmt.Errorf("invalid scheduled message reservation amount")
	}
	if value.Exponent() < -6 {
		return nil, fmt.Errorf("reservation amount supports a maximum of six decimal places")
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to start bulk scheduled billing transaction: %w", err)
	}
	defer tx.Rollback()

	for i := range messages {
		message := &messages[i]

		if err := validateScheduledAccountOwnership(
			ctx, tx, merchantID, message.WhatsAppAccountID,
		); err != nil {
			return nil, fmt.Errorf(
				"account validation failed for recipient %s: %w",
				message.Recipient,
				err,
			)
		}

		historyID, err := insertBillableScheduledMessage(ctx, tx, message)
		if err != nil {
			return nil, fmt.Errorf(
				"failed to save scheduled message for %s: %w",
				message.Recipient,
				err,
			)
		}

		reference := fmt.Sprintf("message-reservation-%d", historyID)
		description := fmt.Sprintf(
			"Scheduled WhatsApp message reservation #%d",
			historyID,
		)

		if err := reserveFundsTx(
			ctx,
			tx,
			merchantID,
			value,
			reference,
			description,
			&historyID,
		); err != nil {
			return nil, fmt.Errorf(
				"wallet reservation failed for recipient %s: %w",
				message.Recipient,
				err,
			)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit bulk scheduled messages and reservations: %w", err)
	}

	return messages, nil
}

// releaseScheduledReservationTx releases a scheduled message reservation
// inside the caller's existing transaction.
// Legacy scheduled messages without a reservation are left unchanged.
func releaseScheduledReservationTx(
	ctx context.Context,
	tx *sql.Tx,
	historyID int64,
	description string,
) error {
	var merchantID int64
	var reservationReference string
	var status string

	err := tx.QueryRowContext(
		ctx,
		`SELECT merchant_id, reference, status
		FROM merchant_wallet_transactions
		WHERE message_history_id = ?
			AND transaction_type = 'reservation'
		FOR UPDATE`,
		historyID,
	).Scan(
		&merchantID,
		&reservationReference,
		&status,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to find scheduled message reservation: %w", err)
	}

	// A webhook may already have settled or released this reservation.
	if status != "completed" {
		return nil
	}

	releaseReference := fmt.Sprintf("message-release-%d", historyID)

	if err := releaseFundsTx(
		ctx,
		tx,
		merchantID,
		reservationReference,
		releaseReference,
		description,
	); err != nil {
		return fmt.Errorf("failed to release scheduled message reservation: %w", err)
	}

	return nil
}
