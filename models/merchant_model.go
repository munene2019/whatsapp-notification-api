package models

import "time"

type Merchant struct {
	ID           int64     `json:"id"`
	BusinessName string    `json:"business_name"`
	Email        string    `json:"email,omitempty"`
	APIKeyHash   string    `json:"-"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
