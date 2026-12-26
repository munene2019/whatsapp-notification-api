package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"whatsapp-notification-api/models"
)

type ScheduledRepository struct {
	DB *sql.DB
}

func NewScheduledRepository(db *sql.DB) *ScheduledRepository {
	return &ScheduledRepository{DB: db}
}

func scheduledAccountID(message models.ScheduledMessage) any {
	if message.WhatsAppAccountID == nil {
		return nil
	}
	return *message.WhatsAppAccountID
}

// Verify that the WhatsApp account belongs to the merchant.
// FOR UPDATE keeps the account ownership check within the transaction.
func validateScheduledAccountOwnership(
	ctx context.Context,
	tx *sql.Tx,
	merchantID int64,
	accountID *int64,
) error {
	if merchantID <= 0 {
		return fmt.Errorf("invalid merchant ID")
	}

	if accountID == nil || *accountID <= 0 {
		return fmt.Errorf("valid WhatsApp account ID is required")
	}

	var id int64
	err := tx.QueryRowContext(
		ctx,
		`SELECT id
		FROM whatsapp_accounts
		WHERE id = ? AND merchant_id = ?
		FOR UPDATE`,
		*accountID,
		merchantID,
	).Scan(&id)

	if err == sql.ErrNoRows {
		return fmt.Errorf("WhatsApp account does not belong to this merchant")
	}
	if err != nil {
		return fmt.Errorf("failed to validate WhatsApp account ownership: %w", err)
	}

	return nil
}

// Insert the matching message_history record inside the same transaction.
func insertScheduledHistory(
	ctx context.Context,
	tx *sql.Tx,
	scheduledMessageID int64,
	message models.ScheduledMessage,
) error {
	_, err := tx.ExecContext(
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
		scheduledAccountID(message),
		message.Recipient,
		message.TemplateName,
		message.LanguageCode,
		string(message.Payload),
		scheduledMessageID,
		message.ScheduledAt.UTC(),
	)

	if err != nil {
		return fmt.Errorf("failed to create scheduled message history: %w", err)
	}

	return nil
}

func insertScheduledMessage(
	ctx context.Context,
	tx *sql.Tx,
	message *models.ScheduledMessage,
) error {
	if message.Payload == nil || len(message.Payload) == 0 ||
		!json.Valid(message.Payload) {
		return fmt.Errorf("invalid WhatsApp payload")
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
		return fmt.Errorf("failed to save scheduled message: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get scheduled message ID: %w", err)
	}

	message.ID = id
	message.Status = "pending"

	if err := insertScheduledHistory(ctx, tx, id, *message); err != nil {
		return err
	}

	return nil
}

// Save a single scheduled message.
// Retained for internal use; merchant-facing handlers should use CreateForMerchant.
func (r *ScheduledRepository) Create(
	ctx context.Context,
	message models.ScheduledMessage,
) (*models.ScheduledMessage, error) {
	return r.create(ctx, 0, message)
}

// Save a single scheduled message after validating account ownership.
func (r *ScheduledRepository) CreateForMerchant(
	ctx context.Context,
	merchantID int64,
	message models.ScheduledMessage,
) (*models.ScheduledMessage, error) {
	if merchantID <= 0 {
		return nil, fmt.Errorf("invalid merchant ID")
	}
	return r.create(ctx, merchantID, message)
}

func (r *ScheduledRepository) create(
	ctx context.Context,
	merchantID int64,
	message models.ScheduledMessage,
) (*models.ScheduledMessage, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	if merchantID > 0 {
		if err := validateScheduledAccountOwnership(
			ctx, tx, merchantID, message.WhatsAppAccountID,
		); err != nil {
			return nil, err
		}
	}

	if err := insertScheduledMessage(ctx, tx, &message); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit scheduled message: %w", err)
	}

	return &message, nil
}

// Save multiple scheduled messages and their history records in one transaction.
// Retained for internal use; merchant-facing handlers should use CreateBulkForMerchant.
func (r *ScheduledRepository) CreateBulk(
	ctx context.Context,
	messages []models.ScheduledMessage,
) ([]models.ScheduledMessage, error) {
	return r.createBulk(ctx, 0, messages)
}

// Save multiple scheduled messages after validating ownership of every account.
func (r *ScheduledRepository) CreateBulkForMerchant(
	ctx context.Context,
	merchantID int64,
	messages []models.ScheduledMessage,
) ([]models.ScheduledMessage, error) {
	if merchantID <= 0 {
		return nil, fmt.Errorf("invalid merchant ID")
	}
	return r.createBulk(ctx, merchantID, messages)
}

func (r *ScheduledRepository) createBulk(
	ctx context.Context,
	merchantID int64,
	messages []models.ScheduledMessage,
) ([]models.ScheduledMessage, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	for i := range messages {
		if merchantID > 0 {
			if err := validateScheduledAccountOwnership(
				ctx, tx, merchantID, messages[i].WhatsAppAccountID,
			); err != nil {
				return nil, fmt.Errorf(
					"account validation failed for recipient %s: %w",
					messages[i].Recipient,
					err,
				)
			}
		}

		if err := insertScheduledMessage(ctx, tx, &messages[i]); err != nil {
			return nil, fmt.Errorf(
				"failed to save scheduled message for %s: %w",
				messages[i].Recipient,
				err,
			)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit scheduled messages: %w", err)
	}

	return messages, nil
}

// Retrieve all scheduled messages.
// Retained for internal scheduler use.
func (r *ScheduledRepository) GetAll(
	ctx context.Context,
) ([]models.ScheduledMessage, error) {
	return r.getScheduledMessages(
		ctx,
		`SELECT
			sm.id,
			sm.whatsapp_account_id,
			sm.recipient,
			sm.template_name,
			sm.language_code,
			sm.payload,
			sm.scheduled_at,
			sm.status,
			sm.attempts,
			sm.error_message,
			sm.provider_message_id,
			sm.created_at,
			sm.updated_at
		FROM scheduled_messages sm
		ORDER BY sm.scheduled_at ASC`,
	)
}

// Retrieve scheduled messages belonging to one merchant.
func (r *ScheduledRepository) GetAllByMerchantID(
	ctx context.Context,
	merchantID int64,
) ([]models.ScheduledMessage, error) {
	if merchantID <= 0 {
		return nil, fmt.Errorf("invalid merchant ID")
	}

	return r.getScheduledMessages(
		ctx,
		`SELECT
			sm.id,
			sm.whatsapp_account_id,
			sm.recipient,
			sm.template_name,
			sm.language_code,
			sm.payload,
			sm.scheduled_at,
			sm.status,
			sm.attempts,
			sm.error_message,
			sm.provider_message_id,
			sm.created_at,
			sm.updated_at
		FROM scheduled_messages sm
		INNER JOIN whatsapp_accounts wa
			ON wa.id = sm.whatsapp_account_id
		WHERE wa.merchant_id = ?
		ORDER BY sm.scheduled_at ASC`,
		merchantID,
	)
}

func (r *ScheduledRepository) getScheduledMessages(
	ctx context.Context,
	query string,
	args ...any,
) ([]models.ScheduledMessage, error) {
	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve scheduled messages: %w", err)
	}
	defer rows.Close()

	var messages []models.ScheduledMessage

	for rows.Next() {
		message, err := scanScheduledMessage(rows)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return messages, nil
}

// Retrieve one scheduled message by ID.
func (r *ScheduledRepository) GetByID(
	ctx context.Context,
	id int64,
) (*models.ScheduledMessage, error) {
	row := r.DB.QueryRowContext(
		ctx,
		`SELECT
			id,
			whatsapp_account_id,
			recipient,
			template_name,
			language_code,
			payload,
			scheduled_at,
			status,
			attempts,
			error_message,
			provider_message_id,
			created_at,
			updated_at
		FROM scheduled_messages
		WHERE id = ?`,
		id,
	)

	message, err := scanScheduledMessage(row)
	if err != nil {
		return nil, err
	}

	return &message, nil
}

// Claim due messages for processing.
func (r *ScheduledRepository) ClaimDue(
	ctx context.Context,
	limit int,
) ([]models.ScheduledMessage, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("limit must be greater than zero")
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(
		ctx,
		`SELECT
			id,
			whatsapp_account_id,
			recipient,
			template_name,
			language_code,
			payload,
			scheduled_at,
			status,
			attempts,
			error_message,
			provider_message_id,
			created_at,
			updated_at
		FROM scheduled_messages
		WHERE status = 'pending'
		AND scheduled_at <= UTC_TIMESTAMP(6)
		ORDER BY scheduled_at ASC
		LIMIT ?
		FOR UPDATE`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to find due messages: %w", err)
	}

	var messages []models.ScheduledMessage

	for rows.Next() {
		message, err := scanScheduledMessage(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}

	if err := rows.Close(); err != nil {
		return nil, err
	}

	for _, message := range messages {
		_, err := tx.ExecContext(
			ctx,
			`UPDATE scheduled_messages
			SET status = 'processing', attempts = attempts + 1
			WHERE id = ? AND status = 'pending'`,
			message.ID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to claim message %d: %w", message.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to claim messages: %w", err)
	}

	for i := range messages {
		messages[i].Status = "processing"
		messages[i].Attempts++
	}

	return messages, nil
}

// Mark a message as accepted by the WhatsApp API and save its provider ID.
// Billing is settled later by the delivery-status webhook.
func (r *ScheduledRepository) MarkSent(
	ctx context.Context,
	id int64,
	providerMessageID string,
) error {
	if providerMessageID == "" {
		return fmt.Errorf("provider message ID is required")
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(
		ctx,
		`UPDATE scheduled_messages
		SET status = 'sent',
			provider_message_id = ?,
			error_message = NULL
		WHERE id = ? AND status = 'processing'`,
		providerMessageID,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to mark scheduled message as sent: %w", err)
	}

	if err := checkAffectedRows(result); err != nil {
		return err
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE message_history
		SET provider_message_id = ?,
			status = CASE
				WHEN status IN ('delivered', 'read', 'failed') THEN status
				ELSE 'accepted'
			END,
			submitted_at = COALESCE(submitted_at, UTC_TIMESTAMP(6))
		WHERE scheduled_message_id = ?`,
		providerMessageID,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to update scheduled message history: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit sent message update: %w", err)
	}

	return nil
}

// Mark a message as failed and release its wallet reservation.
func (r *ScheduledRepository) MarkFailed(
	ctx context.Context,
	id int64,
	messageError string,
) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(
		ctx,
		`UPDATE scheduled_messages
		SET status = 'failed',
			error_message = ?
		WHERE id = ? AND status = 'processing'`,
		messageError,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to mark scheduled message as failed: %w", err)
	}

	if err := checkAffectedRows(result); err != nil {
		return err
	}

	var historyID int64
	err = tx.QueryRowContext(
		ctx,
		`SELECT id
		FROM message_history
		WHERE scheduled_message_id = ?
		FOR UPDATE`,
		id,
	).Scan(&historyID)

	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("failed to find scheduled message history: %w", err)
	}

	if err == nil {
		_, err = tx.ExecContext(
			ctx,
			`UPDATE message_history
			SET status = 'failed',
				error_message = ?
			WHERE id = ?`,
			messageError,
			historyID,
		)
		if err != nil {
			return fmt.Errorf("failed to update failed message history: %w", err)
		}

		if err := releaseScheduledReservationTx(
			ctx,
			tx,
			historyID,
			fmt.Sprintf("Scheduled WhatsApp message #%d failed", id),
		); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit failed message update: %w", err)
	}

	return nil
}

// Cancel a pending scheduled message.
// Retained for internal use; merchant-facing handlers should use CancelByMerchantID.
func (r *ScheduledRepository) Cancel(
	ctx context.Context,
	id int64,
) error {
	return r.cancel(ctx, id, 0)
}

// Cancel a pending scheduled message only if it belongs to the merchant.
func (r *ScheduledRepository) CancelByMerchantID(
	ctx context.Context,
	id int64,
	merchantID int64,
) error {
	if merchantID <= 0 {
		return fmt.Errorf("invalid merchant ID")
	}
	return r.cancel(ctx, id, merchantID)
}

func (r *ScheduledRepository) cancel(
	ctx context.Context,
	id int64,
	merchantID int64,
) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Lock and verify the scheduled message before changing its status.
	var messageID int64
	query := `SELECT sm.id
		FROM scheduled_messages sm`

	if merchantID > 0 {
		query += ` INNER JOIN whatsapp_accounts wa
			ON wa.id = sm.whatsapp_account_id`
	}

	query += ` WHERE sm.id = ? AND sm.status = 'pending'`

	args := []any{id}
	if merchantID > 0 {
		query += ` AND wa.merchant_id = ?`
		args = append(args, merchantID)
	}
	query += ` FOR UPDATE`

	err = tx.QueryRowContext(ctx, query, args...).Scan(&messageID)
	if err == sql.ErrNoRows {
		return fmt.Errorf("message not found, does not belong to this merchant, or is no longer pending")
	}
	if err != nil {
		return fmt.Errorf("failed to validate scheduled message: %w", err)
	}

	// Lock the matching history record before updating or releasing funds.
	var historyID int64
	historyErr := tx.QueryRowContext(
		ctx,
		`SELECT id
		FROM message_history
		WHERE scheduled_message_id = ?
		FOR UPDATE`,
		messageID,
	).Scan(&historyID)

	if historyErr != nil && historyErr != sql.ErrNoRows {
		return fmt.Errorf("failed to find scheduled message history: %w", historyErr)
	}

	result, err := tx.ExecContext(
		ctx,
		`UPDATE scheduled_messages
		SET status = 'cancelled'
		WHERE id = ? AND status = 'pending'`,
		messageID,
	)
	if err != nil {
		return fmt.Errorf("failed to cancel scheduled message: %w", err)
	}

	if err := checkAffectedRows(result); err != nil {
		return err
	}

	if historyErr == nil {
		_, err = tx.ExecContext(
			ctx,
			`UPDATE message_history
			SET status = 'cancelled'
			WHERE id = ? AND status = 'pending'`,
			historyID,
		)
		if err != nil {
			return fmt.Errorf("failed to update cancelled message history: %w", err)
		}

		if err := releaseScheduledReservationTx(
			ctx,
			tx,
			historyID,
			fmt.Sprintf("Scheduled WhatsApp message #%d cancelled", messageID),
		); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit cancellation: %w", err)
	}

	return nil
}

// Scan a database row into a ScheduledMessage.
func scanScheduledMessage(scanner interface {
	Scan(dest ...any) error
}) (models.ScheduledMessage, error) {
	var message models.ScheduledMessage
	var payload []byte
	var accountID sql.NullInt64
	var errorMessage sql.NullString
	var providerMessageID sql.NullString

	err := scanner.Scan(
		&message.ID,
		&accountID,
		&message.Recipient,
		&message.TemplateName,
		&message.LanguageCode,
		&payload,
		&message.ScheduledAt,
		&message.Status,
		&message.Attempts,
		&errorMessage,
		&providerMessageID,
		&message.CreatedAt,
		&message.UpdatedAt,
	)
	if err != nil {
		return message, err
	}

	message.Payload = json.RawMessage(payload)

	if accountID.Valid {
		message.WhatsAppAccountID = &accountID.Int64
	}

	if errorMessage.Valid {
		message.ErrorMessage = &errorMessage.String
	}

	if providerMessageID.Valid {
		message.ProviderMessageID = &providerMessageID.String
	}

	return message, nil
}

func checkAffectedRows(result sql.Result) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return fmt.Errorf("message not found or no longer in the required status")
	}

	return nil
}

func IsValidStatus(status string) bool {
	switch strings.ToLower(status) {
	case "pending", "processing", "sent", "failed", "cancelled":
		return true
	default:
		return false
	}
}
