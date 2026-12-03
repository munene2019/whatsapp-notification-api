package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"whatsapp-notification-api/models"
)

type MerchantRepository struct {
	DB *sql.DB
}

func NewMerchantRepository(db *sql.DB) *MerchantRepository {
	return &MerchantRepository{DB: db}
}

// Create a new merchant.
func (r *MerchantRepository) CreateMerchant(
	ctx context.Context,
	merchant *models.Merchant,
) (int64, error) {

	if merchant.BusinessName == "" {
		return 0, fmt.Errorf("business name is required")
	}

	result, err := r.DB.ExecContext(
		ctx,
		`INSERT INTO merchants
			(business_name, email, status)
		 VALUES (?, NULLIF(?, ''), ?)`,
		merchant.BusinessName,
		merchant.Email,
		"active",
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create merchant: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to retrieve merchant ID: %w", err)
	}

	return id, nil
}

// Retrieve a merchant using its ID.
func (r *MerchantRepository) GetMerchantByID(
	ctx context.Context,
	id int64,
) (*models.Merchant, error) {

	var merchant models.Merchant
	var email sql.NullString

	err := r.DB.QueryRowContext(
		ctx,
		`SELECT
			id,
			business_name,
			email,
			status,
			created_at,
			updated_at
		 FROM merchants
		 WHERE id = ?`,
		id,
	).Scan(
		&merchant.ID,
		&merchant.BusinessName,
		&email,
		&merchant.Status,
		&merchant.CreatedAt,
		&merchant.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("merchant not found")
		}
		return nil, fmt.Errorf("failed to retrieve merchant: %w", err)
	}

	if email.Valid {
		merchant.Email = email.String
	}

	return &merchant, nil
}

// Retrieve a merchant using its email address.
func (r *MerchantRepository) GetMerchantByEmail(
	ctx context.Context,
	emailAddress string,
) (*models.Merchant, error) {

	var merchant models.Merchant
	var email sql.NullString

	err := r.DB.QueryRowContext(
		ctx,
		`SELECT
			id,
			business_name,
			email,
			status,
			created_at,
			updated_at
		 FROM merchants
		 WHERE email = ?`,
		emailAddress,
	).Scan(
		&merchant.ID,
		&merchant.BusinessName,
		&email,
		&merchant.Status,
		&merchant.CreatedAt,
		&merchant.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("merchant not found")
		}
		return nil, fmt.Errorf("failed to retrieve merchant by email: %w", err)
	}

	if email.Valid {
		merchant.Email = email.String
	}

	return &merchant, nil
}
