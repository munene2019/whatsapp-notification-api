package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"whatsapp-notification-api/models"
)

// RecordMessageUsage records Meta pricing information for a delivered message.
// Both billable and free messages are recorded for auditing.
// Duplicate webhook deliveries cannot create duplicate usage records.
func (r *ScheduledRepository) RecordMessageUsage(
	ctx context.Context,
	providerMessageID string,
	recipientID string,
	deliveredAt time.Time,
	pricing *models.WhatsAppWebhookPricing,
) error {
	if r == nil || r.DB == nil {
		return fmt.Errorf("database repository is not configured")
	}

	if providerMessageID == "" {
		return fmt.Errorf("provider message ID is required")
	}

	if pricing == nil || pricing.Billable == nil {
		return fmt.Errorf("valid Meta pricing information is required")
	}

	if deliveredAt.IsZero() {
		return fmt.Errorf("delivery timestamp is required")
	}

	var historyID int64
	var merchantID int64
	var accountID int64
	var recipient string
	var messageStatus string
	var databaseDeliveredAt sql.NullTime

	err := r.DB.QueryRowContext(
		ctx,
		`SELECT
			mh.id,
			wa.merchant_id,
			mh.whatsapp_account_id,
			mh.recipient,
			mh.status,
			mh.delivered_at
		FROM message_history mh
		INNER JOIN whatsapp_accounts wa
			ON wa.id = mh.whatsapp_account_id
		WHERE mh.provider_message_id = ?`,
		providerMessageID,
	).Scan(
		&historyID,
		&merchantID,
		&accountID,
		&recipient,
		&messageStatus,
		&databaseDeliveredAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("message history not found for provider message ID")
		}
		return fmt.Errorf("failed to retrieve message for usage recording: %w", err)
	}

	if messageStatus != "delivered" && messageStatus != "read" {
		return fmt.Errorf("message has not been delivered: current status is %s", messageStatus)
	}

	if !databaseDeliveredAt.Valid {
		return fmt.Errorf("message delivery timestamp is not available")
	}

	if recipientID == "" {
		recipientID = recipient
	}

	pricingDetails, err := json.Marshal(pricing)
	if err != nil {
		return fmt.Errorf("failed to encode Meta pricing details: %w", err)
	}

	_, err = r.DB.ExecContext(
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
		databaseDeliveredAt.Time.UTC(),
	)

	if err != nil {
		return fmt.Errorf("failed to record message usage: %w", err)
	}

	return nil
}

func nullIfEmpty(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}
