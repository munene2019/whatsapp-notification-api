package repositories

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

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

	if merchant == nil || strings.TrimSpace(merchant.BusinessName) == "" {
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

// Generate a new API key for a merchant.
// The plaintext key is returned once; only its SHA-256 hash is stored.
func (r *MerchantRepository) GenerateAPIKey(
	ctx context.Context,
	merchantID int64,
) (string, error) {

	if merchantID <= 0 {
		return "", fmt.Errorf("invalid merchant ID")
	}

	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("failed to generate API key: %w", err)
	}

	apiKey := "wa_dev_" + base64.RawURLEncoding.EncodeToString(randomBytes)
	apiKeyHash := hashAPIKey(apiKey)

	result, err := r.DB.ExecContext(
		ctx,
		`UPDATE merchants
		 SET api_key_hash = ?
		 WHERE id = ? AND status = 'active'`,
		apiKeyHash,
		merchantID,
	)
	if err != nil {
		return "", fmt.Errorf("failed to save API key: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("failed to verify API key update: %w", err)
	}

	if rowsAffected == 0 {
		return "", fmt.Errorf("active merchant not found")
	}

	return apiKey, nil
}

// Retrieve an active merchant using its API key.
func (r *MerchantRepository) GetMerchantByAPIKey(
	ctx context.Context,
	apiKey string,
) (*models.Merchant, error) {

	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, fmt.Errorf("API key is required")
	}

	apiKeyHash := hashAPIKey(apiKey)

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
		 WHERE api_key_hash = ?
		   AND status = 'active'`,
		apiKeyHash,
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
			return nil, fmt.Errorf("invalid API key or inactive merchant")
		}
		return nil, fmt.Errorf("failed to authenticate merchant: %w", err)
	}

	if email.Valid {
		merchant.Email = email.String
	}

	return &merchant, nil
}

// Hash an API key using SHA-256.
func hashAPIKey(apiKey string) string {
	sum := sha256.Sum256([]byte(apiKey))
	return hex.EncodeToString(sum[:])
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
