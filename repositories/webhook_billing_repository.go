package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"whatsapp-notification-api/models"
)

// ProcessWebhookStatus atomically updates message delivery status,
// records Meta usage, and settles any merchant wallet reservation.
func (r *ScheduledRepository) ProcessWebhookStatus(
	ctx context.Context,
	providerMessageID string,
	status string,
	eventTime time.Time,
	messageError string,
	recipientID string,
	pricing *models.WhatsAppWebhookPricing,
) error {
	if r == nil || r.DB == nil {
		return fmt.Errorf("database repository is not configured")
	}
	if providerMessageID == "" {
		return fmt.Errorf("provider message ID is required")
	}

	switch status {
	case "sent", "delivered", "read", "failed":
	default:
		return fmt.Errorf("unsupported webhook status: %s", status)
	}

	if eventTime.IsZero() {
		return fmt.Errorf("webhook event timestamp is required")
	}

	eventTime = eventTime.UTC()

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin webhook transaction: %w", err)
	}
	defer tx.Rollback()

	var historyID int64
	var existingStatus string

	err = tx.QueryRowContext(
		ctx,
		`SELECT id, status
		FROM message_history
		WHERE provider_message_id = ?
		FOR UPDATE`,
		providerMessageID,
	).Scan(&historyID, &existingStatus)

	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf(
				"no message history found for provider message ID: %s",
				providerMessageID,
			)
		}
		return fmt.Errorf("failed to lock message history: %w", err)
	}

	// Allow normal forward progression:
	// sent -> delivered -> read.
	//
	// Failed is terminal. Delivered and read cannot be downgraded
	// by late sent or failed events.
	finalStatus := existingStatus

	switch existingStatus {
	case "failed":
		finalStatus = "failed"

	case "read":
		finalStatus = "read"

	case "delivered":
		if status == "read" {
			finalStatus = "read"
		} else {
			finalStatus = "delivered"
		}

	default:
		finalStatus = status
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE message_history
		SET
			status = ?,

			sent_at = CASE
				WHEN ? = 'sent'
					THEN COALESCE(sent_at, ?)
				ELSE sent_at
			END,

			delivered_at = CASE
				WHEN ? IN ('delivered', 'read')
					THEN COALESCE(delivered_at, ?)
				ELSE delivered_at
			END,

			read_at = CASE
				WHEN ? = 'read'
					THEN COALESCE(read_at, ?)
				ELSE read_at
			END,

			error_message = CASE
				WHEN ? = 'failed' THEN NULLIF(?, '')
				ELSE error_message
			END

		WHERE id = ?`,
		finalStatus,
		status,
		eventTime,
		status,
		eventTime,
		status,
		eventTime,
		status,
		messageError,
		historyID,
	)
	if err != nil {
		return fmt.Errorf("failed to update webhook message status: %w", err)
	}

	// Settle the merchant reservation only when the final message status
	// provides a definitive outcome.
	switch {
	case finalStatus == "failed":
		if err := settleMessageReservation(
			ctx,
			tx,
			historyID,
			false,
			"WhatsApp message failed; reserved funds released",
		); err != nil {
			return err
		}

	case (finalStatus == "delivered" || finalStatus == "read") &&
		pricing != nil &&
		pricing.Billable != nil:

		if err := settleMessageReservation(
			ctx,
			tx,
			historyID,
			*pricing.Billable,
			func() string {
				if *pricing.Billable {
					return "Billable WhatsApp message charge"
				}
				return "Meta marked message non-billable; reserved funds released"
			}(),
		); err != nil {
			return err
		}
	}

	// Record Meta usage only when Meta explicitly supplies a billable
	// decision. Missing pricing metadata is not interpreted as free usage.
	if (finalStatus == "delivered" || finalStatus == "read") &&
		pricing != nil &&
		pricing.Billable != nil {

		var merchantID int64
		var accountID int64
		var storedRecipient string
		var deliveredAt sql.NullTime

		err = tx.QueryRowContext(
			ctx,
			`SELECT
				wa.merchant_id,
				mh.whatsapp_account_id,
				mh.recipient,
				mh.delivered_at
			FROM message_history mh
			INNER JOIN whatsapp_accounts wa
				ON wa.id = mh.whatsapp_account_id
			WHERE mh.id = ?`,
			historyID,
		).Scan(
			&merchantID,
			&accountID,
			&storedRecipient,
			&deliveredAt,
		)
		if err != nil {
			return fmt.Errorf("failed to retrieve usage ownership details: %w", err)
		}

		if !deliveredAt.Valid {
			return fmt.Errorf("message delivery timestamp is unavailable")
		}

		if recipientID == "" {
			recipientID = storedRecipient
		}

		pricingDetails, err := json.Marshal(pricing)
		if err != nil {
			return fmt.Errorf("failed to encode Meta pricing details: %w", err)
		}

		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO message_usage_records
			(
				message_history_id,
				merchant_id,
				whatsapp_account_id,
				provider_message_id,
				recipient_id,
				meta_billable,
				pricing_model,
				pricing_category,
				pricing_type,
				pricing_subtype,
				pricing_details,
				delivered_at
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE id = id`,
			historyID,
			merchantID,
			accountID,
			providerMessageID,
			recipientID,
			*pricing.Billable,
			nullIfEmpty(pricing.PricingModel),
			nullIfEmpty(pricing.Category),
			nullIfEmpty(pricing.Type),
			nullIfEmpty(pricing.Subtype),
			string(pricingDetails),
			deliveredAt.Time.UTC(),
		)
		if err != nil {
			return fmt.Errorf("failed to record message usage: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit webhook transaction: %w", err)
	}

	return nil
}

// settleMessageReservation settles the reservation associated with a message.
// billable=true charges the reserved amount.
// billable=false releases the reserved amount.
// The operation is idempotent because the reservation is locked and its
// status is changed to reversed in the same transaction.
func settleMessageReservation(
	ctx context.Context,
	tx *sql.Tx,
	historyID int64,
	billable bool,
	description string,
) error {
	var merchantID int64
	var walletID int64
	var reservationAmountText string
	var reservationCurrency string
	var reservationStatus string

	err := tx.QueryRowContext(
		ctx,
		`SELECT
			merchant_id,
			wallet_id,
			amount,
			currency,
			status
		FROM merchant_wallet_transactions
		WHERE message_history_id = ?
			AND transaction_type = 'reservation'
		FOR UPDATE`,
		historyID,
	).Scan(
		&merchantID,
		&walletID,
		&reservationAmountText,
		&reservationCurrency,
		&reservationStatus,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			// Messages sent before wallet reservations were introduced
			// have no reservation to settle.
			return nil
		}
		return fmt.Errorf("failed to retrieve message wallet reservation: %w", err)
	}

	if reservationStatus == "reversed" {
		// A previous webhook already charged or released this reservation.
		return nil
	}

	if reservationStatus != "completed" {
		return fmt.Errorf("message wallet reservation is not in a settleable state")
	}

	if reservationCurrency != "KES" {
		return fmt.Errorf("unsupported reservation currency: %s", reservationCurrency)
	}

	amount, err := decimal.NewFromString(reservationAmountText)
	if err != nil || !amount.IsPositive() {
		return fmt.Errorf("message wallet reservation has an invalid amount")
	}

	var availableText string
	var reservedText string
	var walletCurrency string

	err = tx.QueryRowContext(
		ctx,
		`SELECT
			available_balance,
			reserved_balance,
			currency
		FROM merchant_wallets
		WHERE id = ? AND merchant_id = ?
		FOR UPDATE`,
		walletID,
		merchantID,
	).Scan(
		&availableText,
		&reservedText,
		&walletCurrency,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("wallet for message reservation was not found")
		}
		return fmt.Errorf("failed to lock message wallet: %w", err)
	}

	if walletCurrency != reservationCurrency {
		return fmt.Errorf("wallet and reservation currencies do not match")
	}

	available, err := decimal.NewFromString(availableText)
	if err != nil {
		return fmt.Errorf("invalid available wallet balance: %w", err)
	}

	reserved, err := decimal.NewFromString(reservedText)
	if err != nil {
		return fmt.Errorf("invalid reserved wallet balance: %w", err)
	}

	if reserved.LessThan(amount) {
		return fmt.Errorf("reserved wallet balance is lower than the message reservation")
	}

	newAvailable := available
	newReserved := reserved.Sub(amount)

	transactionType := "release"
	reference := fmt.Sprintf("message-release-%d", historyID)

	if billable {
		transactionType = "message_charge"
		reference = fmt.Sprintf("message-charge-%d", historyID)
	} else {
		newAvailable = available.Add(amount)
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE merchant_wallets
		SET available_balance = ?,
			reserved_balance = ?
		WHERE id = ?`,
		newAvailable.StringFixed(6),
		newReserved.StringFixed(6),
		walletID,
	)
	if err != nil {
		return fmt.Errorf("failed to update wallet balances during settlement: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO merchant_wallet_transactions
		(
			merchant_id,
			wallet_id,
			message_history_id,
			transaction_type,
			amount,
			currency,
			reference,
			description,
			status
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'completed')`,
		merchantID,
		walletID,
		historyID,
		transactionType,
		amount.StringFixed(6),
		reservationCurrency,
		reference,
		description,
	)
	if err != nil {
		return fmt.Errorf("failed to record wallet settlement: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE merchant_wallet_transactions
		SET status = 'reversed'
		WHERE message_history_id = ?
			AND transaction_type = 'reservation'
			AND status = 'completed'`,
		historyID,
	)
	if err != nil {
		return fmt.Errorf("failed to close wallet reservation: %w", err)
	}

	return nil
}
