package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"whatsapp-notification-api/models"
)

type WhatsAppAccountRepository struct {
	DB *sql.DB
}

func NewWhatsAppAccountRepository(db *sql.DB) *WhatsAppAccountRepository {
	return &WhatsAppAccountRepository{
		DB: db,
	}
}

func (r *WhatsAppAccountRepository) CreateWhatsAppAccount(
	ctx context.Context,
	account *models.WhatsAppAccount,
) (int64, error) {

	if account == nil {
		return 0, fmt.Errorf("WhatsApp account is required")
	}

	result, err := r.DB.ExecContext(
		ctx,
		`INSERT INTO whatsapp_accounts (
			merchant_id,
			meta_business_id,
			waba_id,
			phone_number_id,
			display_phone_number,
			verified_name,
			access_token_encrypted,
			token_expires_at,
			connection_status,
			connected_at
		) VALUES (?, NULLIF(?, ''), ?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?)`,
		account.MerchantID,
		account.MetaBusinessID,
		account.WABAID,
		account.PhoneNumberID,
		account.DisplayPhoneNumber,
		account.VerifiedName,
		account.AccessTokenEncrypted,
		account.TokenExpiresAt,
		account.ConnectionStatus,
		account.ConnectedAt,
	)

	if err != nil {
		return 0, fmt.Errorf("failed to create WhatsApp account: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get WhatsApp account ID: %w", err)
	}

	return id, nil
}

// CreateOrReconnectWhatsAppAccount creates a new account or reconnects
// an existing account belonging to the same merchant.
func (r *WhatsAppAccountRepository) CreateOrReconnectWhatsAppAccount(
	ctx context.Context,
	account *models.WhatsAppAccount,
) (int64, error) {

	if account == nil {
		return 0, fmt.Errorf("WhatsApp account is required")
	}

	if account.MerchantID <= 0 {
		return 0, fmt.Errorf("valid merchant ID is required")
	}

	if account.PhoneNumberID == "" {
		return 0, fmt.Errorf("WhatsApp phone number ID is required")
	}

	if account.WABAID == "" {
		return 0, fmt.Errorf("WhatsApp Business Account ID is required")
	}

	if account.AccessTokenEncrypted == "" {
		return 0, fmt.Errorf("encrypted access token is required")
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to start WhatsApp account transaction: %w", err)
	}
	defer tx.Rollback()

	var existingID int64
	var existingMerchantID int64

	err = tx.QueryRowContext(
		ctx,
		`SELECT id, merchant_id
		 FROM whatsapp_accounts
		 WHERE phone_number_id = ?
		 FOR UPDATE`,
		account.PhoneNumberID,
	).Scan(&existingID, &existingMerchantID)

	if err != nil && err != sql.ErrNoRows {
		return 0, fmt.Errorf("failed to check existing WhatsApp account: %w", err)
	}

	var accountID int64

	if err == nil {
		if existingMerchantID != account.MerchantID {
			return 0, fmt.Errorf(
				"this WhatsApp phone number is already connected to another merchant",
			)
		}

		_, err = tx.ExecContext(
			ctx,
			`UPDATE whatsapp_accounts
			 SET meta_business_id = NULLIF(?, ''),
			     waba_id = ?,
			     display_phone_number = NULLIF(?, ''),
			     verified_name = NULLIF(?, ''),
			     access_token_encrypted = ?,
			     token_expires_at = ?,
			     connection_status = 'connected',
			     connected_at = COALESCE(?, CURRENT_TIMESTAMP(6)),
			     disconnected_at = NULL
			 WHERE id = ?`,
			account.MetaBusinessID,
			account.WABAID,
			account.DisplayPhoneNumber,
			account.VerifiedName,
			account.AccessTokenEncrypted,
			account.TokenExpiresAt,
			account.ConnectedAt,
			existingID,
		)

		if err != nil {
			return 0, fmt.Errorf("failed to reconnect WhatsApp account: %w", err)
		}

		accountID = existingID

	} else {
		result, insertErr := tx.ExecContext(
			ctx,
			`INSERT INTO whatsapp_accounts (
				merchant_id,
				meta_business_id,
				waba_id,
				phone_number_id,
				display_phone_number,
				verified_name,
				access_token_encrypted,
				token_expires_at,
				connection_status,
				connected_at
			) VALUES (?, NULLIF(?, ''), ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, 'connected', COALESCE(?, CURRENT_TIMESTAMP(6)))`,
			account.MerchantID,
			account.MetaBusinessID,
			account.WABAID,
			account.PhoneNumberID,
			account.DisplayPhoneNumber,
			account.VerifiedName,
			account.AccessTokenEncrypted,
			account.TokenExpiresAt,
			account.ConnectedAt,
		)

		if insertErr != nil {
			return 0, fmt.Errorf("failed to create WhatsApp account: %w", insertErr)
		}

		accountID, err = result.LastInsertId()
		if err != nil {
			return 0, fmt.Errorf("failed to get WhatsApp account ID: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("failed to save WhatsApp account: %w", err)
	}

	return accountID, nil
}

// GetWhatsAppAccountByID retrieves an account by ID.
// Use the merchant-scoped method for merchant-authorized operations.
func (r *WhatsAppAccountRepository) GetWhatsAppAccountByID(
	ctx context.Context,
	id int64,
) (*models.WhatsAppAccount, error) {

	return r.getWhatsAppAccount(ctx, id, 0)
}

// GetWhatsAppAccountByMerchantID retrieves an account only if
// it belongs to the specified merchant.
func (r *WhatsAppAccountRepository) GetWhatsAppAccountByMerchantID(
	ctx context.Context,
	accountID int64,
	merchantID int64,
) (*models.WhatsAppAccount, error) {

	if accountID <= 0 {
		return nil, fmt.Errorf("valid WhatsApp account ID is required")
	}

	if merchantID <= 0 {
		return nil, fmt.Errorf("valid merchant ID is required")
	}

	return r.getWhatsAppAccount(ctx, accountID, merchantID)
}

func (r *WhatsAppAccountRepository) getWhatsAppAccount(
	ctx context.Context,
	id int64,
	merchantID int64,
) (*models.WhatsAppAccount, error) {

	account := &models.WhatsAppAccount{}

	var metaBusinessID sql.NullString
	var displayPhoneNumber sql.NullString
	var verifiedName sql.NullString
	var tokenExpiresAt sql.NullTime
	var connectedAt sql.NullTime
	var disconnectedAt sql.NullTime

	query := `SELECT
		id,
		merchant_id,
		meta_business_id,
		waba_id,
		phone_number_id,
		display_phone_number,
		verified_name,
		access_token_encrypted,
		token_expires_at,
		connection_status,
		connected_at,
		disconnected_at,
		created_at,
		updated_at
	FROM whatsapp_accounts
	WHERE id = ?`

	args := []any{id}

	if merchantID > 0 {
		query += ` AND merchant_id = ?`
		args = append(args, merchantID)
	}

	err := r.DB.QueryRowContext(
		ctx,
		query,
		args...,
	).Scan(
		&account.ID,
		&account.MerchantID,
		&metaBusinessID,
		&account.WABAID,
		&account.PhoneNumberID,
		&displayPhoneNumber,
		&verifiedName,
		&account.AccessTokenEncrypted,
		&tokenExpiresAt,
		&account.ConnectionStatus,
		&connectedAt,
		&disconnectedAt,
		&account.CreatedAt,
		&account.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("WhatsApp account not found")
		}

		return nil, fmt.Errorf("failed to retrieve WhatsApp account: %w", err)
	}

	account.MetaBusinessID = metaBusinessID.String
	account.DisplayPhoneNumber = displayPhoneNumber.String
	account.VerifiedName = verifiedName.String

	if tokenExpiresAt.Valid {
		account.TokenExpiresAt = &tokenExpiresAt.Time
	}

	if connectedAt.Valid {
		account.ConnectedAt = &connectedAt.Time
	}

	if disconnectedAt.Valid {
		account.DisconnectedAt = &disconnectedAt.Time
	}

	return account, nil
}

func (r *WhatsAppAccountRepository) GetByPhoneNumberID(
	ctx context.Context,
	phoneNumberID string,
) (*models.WhatsAppAccount, error) {

	var id int64

	err := r.DB.QueryRowContext(
		ctx,
		`SELECT id
		 FROM whatsapp_accounts
		 WHERE phone_number_id = ?`,
		phoneNumberID,
	).Scan(&id)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("WhatsApp account not found")
		}

		return nil, fmt.Errorf("failed to find WhatsApp account: %w", err)
	}

	return r.GetWhatsAppAccountByID(ctx, id)
}

func (r *WhatsAppAccountRepository) GetAccountsByMerchantID(
	ctx context.Context,
	merchantID int64,
) ([]models.WhatsAppAccount, error) {

	if merchantID <= 0 {
		return nil, fmt.Errorf("valid merchant ID is required")
	}

	rows, err := r.DB.QueryContext(
		ctx,
		`SELECT id
		 FROM whatsapp_accounts
		 WHERE merchant_id = ?
		 ORDER BY id DESC`,
		merchantID,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve merchant WhatsApp accounts: %w", err)
	}

	var accountIDs []int64

	for rows.Next() {
		var id int64

		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan WhatsApp account ID: %w", err)
		}

		accountIDs = append(accountIDs, id)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("failed to read WhatsApp account IDs: %w", err)
	}

	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("failed to close WhatsApp account rows: %w", err)
	}

	accounts := make([]models.WhatsAppAccount, 0, len(accountIDs))

	for _, id := range accountIDs {
		account, err := r.GetWhatsAppAccountByMerchantID(
			ctx,
			id,
			merchantID,
		)
		if err != nil {
			return nil, err
		}

		accounts = append(accounts, *account)
	}

	return accounts, nil
}

func (r *WhatsAppAccountRepository) UpdateConnectionStatus(
	ctx context.Context,
	id int64,
	status string,
) error {

	result, err := r.DB.ExecContext(
		ctx,
		`UPDATE whatsapp_accounts
		 SET connection_status = ?
		 WHERE id = ?`,
		status,
		id,
	)

	if err != nil {
		return fmt.Errorf("failed to update WhatsApp connection status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check connection status update: %w", err)
	}

	if rowsAffected == 0 {
		var exists bool

		err := r.DB.QueryRowContext(
			ctx,
			`SELECT EXISTS(
				SELECT 1 FROM whatsapp_accounts WHERE id = ?
			)`,
			id,
		).Scan(&exists)

		if err != nil {
			return fmt.Errorf("failed to verify WhatsApp account: %w", err)
		}

		if !exists {
			return fmt.Errorf("WhatsApp account not found")
		}
	}

	return nil
}

func (r *WhatsAppAccountRepository) UpdateAccessToken(
	ctx context.Context,
	id int64,
	encryptedToken string,
	expiresAt *time.Time,
) error {

	if encryptedToken == "" {
		return fmt.Errorf("encrypted access token is required")
	}

	result, err := r.DB.ExecContext(
		ctx,
		`UPDATE whatsapp_accounts
		 SET access_token_encrypted = ?,
		     token_expires_at = ?
		 WHERE id = ?`,
		encryptedToken,
		expiresAt,
		id,
	)

	if err != nil {
		return fmt.Errorf("failed to update WhatsApp access token: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check token update: %w", err)
	}

	if rowsAffected == 0 {
		var exists bool

		err := r.DB.QueryRowContext(
			ctx,
			`SELECT EXISTS(
				SELECT 1 FROM whatsapp_accounts WHERE id = ?
			)`,
			id,
		).Scan(&exists)

		if err != nil {
			return fmt.Errorf("failed to verify WhatsApp account: %w", err)
		}

		if !exists {
			return fmt.Errorf("WhatsApp account not found")
		}
	}

	return nil
}
