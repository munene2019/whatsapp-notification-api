package models

import "time"

type WhatsAppAccount struct {
	ID                 int64  `json:"id"`
	MerchantID         int64  `json:"merchant_id"`
	MetaBusinessID     string `json:"meta_business_id,omitempty"`
	WABAID             string `json:"waba_id"`
	PhoneNumberID      string `json:"phone_number_id"`
	DisplayPhoneNumber string `json:"display_phone_number,omitempty"`
	VerifiedName       string `json:"verified_name,omitempty"`

	// Never expose the encrypted access token in API responses.
	AccessTokenEncrypted string `json:"-"`

	TokenExpiresAt   *time.Time `json:"token_expires_at,omitempty"`
	ConnectionStatus string     `json:"connection_status"`
	ConnectedAt      *time.Time `json:"connected_at,omitempty"`
	DisconnectedAt   *time.Time `json:"disconnected_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
