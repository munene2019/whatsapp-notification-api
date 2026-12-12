package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type IncomingMessageRepository struct {
	DB *sql.DB
}

func NewIncomingMessageRepository(db *sql.DB) *IncomingMessageRepository {
	return &IncomingMessageRepository{DB: db}
}

type IncomingMessage struct {
	ID                int64     `json:"id"`
	MerchantID        int64     `json:"merchant_id"`
	WhatsAppAccountID int64     `json:"whatsapp_account_id"`
	PhoneNumberID     string    `json:"phone_number_id"`
	SenderPhone       string    `json:"sender_phone"`
	ProviderMessageID string    `json:"provider_message_id"`
	MessageType       string    `json:"message_type"`
	MessageContent    *string   `json:"message_content,omitempty"`
	MediaID           *string   `json:"media_id,omitempty"`
	MediaMimeType     *string   `json:"media_mime_type,omitempty"`
	ReceivedAt        time.Time `json:"received_at"`
	CreatedAt         time.Time `json:"created_at"`
}

// Save an incoming WhatsApp message.
// Merchant and account are identified using Meta's phone_number_id.
func (r *IncomingMessageRepository) Save(
	ctx context.Context,
	message *IncomingMessage,
) error {
	if message == nil {
		return fmt.Errorf("incoming message is required")
	}

	if message.PhoneNumberID == "" ||
		message.ProviderMessageID == "" ||
		message.SenderPhone == "" ||
		message.MessageType == "" {
		return fmt.Errorf("incomplete incoming message information")
	}

	if message.ReceivedAt.IsZero() {
		message.ReceivedAt = time.Now().UTC()
	}

	result, err := r.DB.ExecContext(
		ctx,
		`INSERT INTO incoming_messages
		(
			merchant_id,
			whatsapp_account_id,
			phone_number_id,
			sender_phone,
			provider_message_id,
			message_type,
			message_content,
			media_id,
			media_mime_type,
			received_at
		)
		SELECT
			wa.merchant_id,
			wa.id,
			wa.phone_number_id,
			?,
			?,
			?,
			?,
			?,
			?,
			?
		FROM whatsapp_accounts wa
		WHERE wa.phone_number_id = ?
		AND wa.connection_status = 'connected'
		ON DUPLICATE KEY UPDATE
			provider_message_id = provider_message_id`,
		message.SenderPhone,
		message.ProviderMessageID,
		message.MessageType,
		message.MessageContent,
		message.MediaID,
		message.MediaMimeType,
		message.ReceivedAt.UTC(),
		message.PhoneNumberID,
	)
	if err != nil {
		return fmt.Errorf("failed to save incoming WhatsApp message: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to verify incoming message save: %w", err)
	}

	if affected == 0 {
		return fmt.Errorf("WhatsApp account not found or not connected for phone number ID")
	}

	return nil
}

// Retrieve all incoming messages belonging to one merchant.
func (r *IncomingMessageRepository) GetByMerchantID(
	ctx context.Context,
	merchantID int64,
) ([]IncomingMessage, error) {
	return r.getMessages(ctx, merchantID, 0)
}

// Retrieve incoming messages belonging to one merchant and WhatsApp account.
func (r *IncomingMessageRepository) GetByMerchantIDAndAccountID(
	ctx context.Context,
	merchantID int64,
	accountID int64,
) ([]IncomingMessage, error) {
	if accountID <= 0 {
		return nil, fmt.Errorf("invalid WhatsApp account ID")
	}

	return r.getMessages(ctx, merchantID, accountID)
}

// Shared retrieval logic with merchant isolation.
func (r *IncomingMessageRepository) getMessages(
	ctx context.Context,
	merchantID int64,
	accountID int64,
) ([]IncomingMessage, error) {
	if merchantID <= 0 {
		return nil, fmt.Errorf("invalid merchant ID")
	}

	query := `SELECT
		id,
		merchant_id,
		whatsapp_account_id,
		phone_number_id,
		sender_phone,
		provider_message_id,
		message_type,
		message_content,
		media_id,
		media_mime_type,
		received_at,
		created_at
	FROM incoming_messages
	WHERE merchant_id = ?`

	args := []interface{}{merchantID}

	if accountID > 0 {
		query += ` AND whatsapp_account_id = ?`
		args = append(args, accountID)
	}

	query += ` ORDER BY received_at DESC, id DESC`

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve incoming messages: %w", err)
	}
	defer rows.Close()

	messages := make([]IncomingMessage, 0)

	for rows.Next() {
		var message IncomingMessage
		var content sql.NullString
		var mediaID sql.NullString
		var mimeType sql.NullString

		err := rows.Scan(
			&message.ID,
			&message.MerchantID,
			&message.WhatsAppAccountID,
			&message.PhoneNumberID,
			&message.SenderPhone,
			&message.ProviderMessageID,
			&message.MessageType,
			&content,
			&mediaID,
			&mimeType,
			&message.ReceivedAt,
			&message.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan incoming message: %w", err)
		}

		if content.Valid {
			message.MessageContent = &content.String
		}

		if mediaID.Valid {
			message.MediaID = &mediaID.String
		}

		if mimeType.Valid {
			message.MediaMimeType = &mimeType.String
		}

		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read incoming messages: %w", err)
	}

	return messages, nil
}
