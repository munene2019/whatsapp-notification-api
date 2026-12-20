package models

import (
	"encoding/json"
	"time"
)

type SendRequest struct {
	WhatsAppAccountID int64    `json:"whatsapp_account_id"`
	MessagingProduct  string   `json:"messaging_product"`
	To                string   `json:"to"`
	Type              string   `json:"type"`
	Template          Template `json:"template"`
}

type BulkRequest struct {
	WhatsAppAccountID int64    `json:"whatsapp_account_id"`
	Recipients        []string `json:"recipients"`
	TemplateName      string   `json:"template_name"`
	Language          string   `json:"language"`
	Parameters        []string `json:"parameters,omitempty"`
}

type ScheduleRequest struct {
	SendRequest
	ScheduledAt time.Time `json:"scheduled_at"`
}

type BulkScheduleRequest struct {
	WhatsAppAccountID int64     `json:"whatsapp_account_id"`
	Recipients        []string  `json:"recipients"`
	Template          Template  `json:"template"`
	ScheduledAt       time.Time `json:"scheduled_at"`
}

type WhatsAppPayload struct {
	MessagingProduct string   `json:"messaging_product"`
	RecipientType    string   `json:"recipient_type"`
	To               string   `json:"to"`
	Type             string   `json:"type"`
	Template         Template `json:"template"`
}

type Template struct {
	Name       string      `json:"name"`
	Language   Language    `json:"language"`
	Components []Component `json:"components,omitempty"`
}

type Language struct {
	Code string `json:"code"`
}

type Component struct {
	Type       string         `json:"type"`
	SubType    string         `json:"sub_type,omitempty"`
	Index      string         `json:"index,omitempty"`
	Parameters []Parameter    `json:"parameters,omitempty"`
	Cards      []CarouselCard `json:"cards,omitempty"`
}

type CarouselCard struct {
	CardIndex  int         `json:"card_index"`
	Components []Component `json:"components"`
}

type Parameter struct {
	Type  string       `json:"type"`
	Text  string       `json:"text,omitempty"`
	Image *MediaObject `json:"image,omitempty"`
}

type MediaObject struct {
	Link string `json:"link,omitempty"`
	ID   string `json:"id,omitempty"`
}

type WhatsAppResponse struct {
	MessagingProduct string `json:"messaging_product"`

	Contacts []struct {
		Input string `json:"input"`
		WaID  string `json:"wa_id"`
	} `json:"contacts"`

	Messages []struct {
		ID string `json:"id"`
	} `json:"messages"`
}

type SendResult struct {
	Phone   string            `json:"phone"`
	Success bool              `json:"success"`
	Data    *WhatsAppResponse `json:"data,omitempty"`
	Error   string            `json:"error,omitempty"`
}

type BulkResponse struct {
	Success bool         `json:"success"`
	Total   int          `json:"total"`
	Results []SendResult `json:"results"`
}

type ScheduledMessage struct {
	ID                int64           `json:"id"`
	WhatsAppAccountID *int64          `json:"whatsapp_account_id,omitempty"`
	Recipient         string          `json:"recipient"`
	TemplateName      string          `json:"template_name"`
	LanguageCode      string          `json:"language"`
	Payload           json.RawMessage `json:"payload"`
	ScheduledAt       time.Time       `json:"scheduled_at"`
	Status            string          `json:"status"`
	Attempts          int             `json:"attempts"`
	ErrorMessage      *string         `json:"error_message,omitempty"`
	ProviderMessageID *string         `json:"provider_message_id,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type ScheduleResponse struct {
	Success bool               `json:"success"`
	Message string             `json:"message"`
	Total   int                `json:"total"`
	Results []ScheduledMessage `json:"results,omitempty"`
}

type MessageHistory struct {
	ID                 int64           `json:"id"`
	WhatsAppAccountID  *int64          `json:"whatsapp_account_id,omitempty"`
	Recipient          string          `json:"recipient"`
	TemplateName       *string         `json:"template_name,omitempty"`
	LanguageCode       *string         `json:"language_code,omitempty"`
	MessageType        string          `json:"message_type"`
	DeliveryMode       string          `json:"delivery_mode"`
	Payload            json.RawMessage `json:"payload,omitempty"`
	ScheduledMessageID *int64          `json:"scheduled_message_id,omitempty"`
	ScheduledAt        *time.Time      `json:"scheduled_at,omitempty"`
	SubmittedAt        *time.Time      `json:"submitted_at,omitempty"`
	SentAt             *time.Time      `json:"sent_at,omitempty"`
	DeliveredAt        *time.Time      `json:"delivered_at,omitempty"`
	ReadAt             *time.Time      `json:"read_at,omitempty"`
	ProviderMessageID  *string         `json:"provider_message_id,omitempty"`
	Status             string          `json:"status"`
	ErrorMessage       *string         `json:"error_message,omitempty"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

type WhatsAppWebhookPayload struct {
	Object string `json:"object"`
	Entry  []struct {
		ID      string `json:"id"`
		Changes []struct {
			Field string `json:"field"`
			Value struct {
				MessagingProduct string `json:"messaging_product"`

				Metadata struct {
					DisplayPhoneNumber string `json:"display_phone_number"`
					PhoneNumberID      string `json:"phone_number_id"`
				} `json:"metadata"`

				Statuses []WhatsAppWebhookStatus  `json:"statuses"`
				Messages []WhatsAppWebhookMessage `json:"messages"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

type WhatsAppWebhookMessage struct {
	From      string                `json:"from"`
	ID        string                `json:"id"`
	Timestamp string                `json:"timestamp"`
	Type      string                `json:"type"`
	Text      *WhatsAppWebhookText  `json:"text,omitempty"`
	Image     *WhatsAppWebhookMedia `json:"image,omitempty"`
	Audio     *WhatsAppWebhookMedia `json:"audio,omitempty"`
	Video     *WhatsAppWebhookMedia `json:"video,omitempty"`
	Document  *WhatsAppWebhookMedia `json:"document,omitempty"`
	Sticker   *WhatsAppWebhookMedia `json:"sticker,omitempty"`
}

type WhatsAppWebhookText struct {
	Body string `json:"body"`
}

type WhatsAppWebhookMedia struct {
	ID       string `json:"id"`
	MimeType string `json:"mime_type"`
	Caption  string `json:"caption,omitempty"`
}

type WhatsAppWebhookStatus struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	Timestamp   string `json:"timestamp"`
	RecipientID string `json:"recipient_id"`

	Pricing *WhatsAppWebhookPricing `json:"pricing,omitempty"`

	Errors []struct {
		Code    int    `json:"code"`
		Title   string `json:"title"`
		Message string `json:"message"`
	} `json:"errors,omitempty"`
}

type WhatsAppWebhookPricing struct {
	Billable     *bool  `json:"billable"`
	PricingModel string `json:"pricing_model"`
	Category     string `json:"category"`
	Type         string `json:"type"`
	Subtype      string `json:"subtype,omitempty"`
}
type WebhookVerificationResponse struct {
	Mode        string `json:"hub.mode"`
	VerifyToken string `json:"hub.verify_token"`
	Challenge   string `json:"hub.challenge"`
}
