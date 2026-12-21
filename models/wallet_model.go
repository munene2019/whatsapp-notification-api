package models

import "time"

// MerchantWallet represents a merchant's prepaid wallet.
type MerchantWallet struct {
	ID               int64     `json:"id"`
	MerchantID       int64     `json:"merchant_id"`
	Currency         string    `json:"currency"`
	AvailableBalance string    `json:"available_balance"`
	ReservedBalance  string    `json:"reserved_balance"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// MerchantWalletTransaction represents a financial ledger entry.
type MerchantWalletTransaction struct {
	ID               int64     `json:"id"`
	MerchantID       int64     `json:"merchant_id"`
	WalletID         int64     `json:"wallet_id"`
	MessageHistoryID *int64    `json:"message_history_id,omitempty"`
	TransactionType  string    `json:"transaction_type"`
	Amount           string    `json:"amount"`
	Currency         string    `json:"currency"`
	Reference        string    `json:"reference"`
	Description      *string   `json:"description,omitempty"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}
