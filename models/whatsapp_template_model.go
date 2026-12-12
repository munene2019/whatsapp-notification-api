package models

import (
	"encoding/json"
	"time"
)

// WhatsAppMessageTemplate represents a WhatsApp message template
// belonging to a merchant's connected WhatsApp account.
type WhatsAppMessageTemplate struct {
	ID                int64           `json:"id"`
	WhatsAppAccountID int64           `json:"whatsapp_account_id"`
	MetaTemplateID    *string         `json:"meta_template_id,omitempty"`
	Name              string          `json:"name"`
	Language          string          `json:"language"`
	Category          string          `json:"category"`
	Components        json.RawMessage `json:"components"`
	Status            string          `json:"status"`
	RejectionReason   *string         `json:"rejection_reason,omitempty"`
	SubmittedAt       *time.Time      `json:"submitted_at,omitempty"`
	StatusUpdatedAt   *time.Time      `json:"status_updated_at,omitempty"`
	LastSyncedAt      *time.Time      `json:"last_synced_at,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}
