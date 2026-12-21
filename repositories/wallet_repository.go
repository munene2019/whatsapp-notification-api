package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"

	"whatsapp-notification-api/models"
)

type WalletRepository struct {
	DB *sql.DB
}

func NewWalletRepository(db *sql.DB) *WalletRepository {
	return &WalletRepository{DB: db}
}

// GetWallet retrieves a merchant's wallet.
func (r *WalletRepository) GetWallet(
	ctx context.Context,
	merchantID int64,
) (*models.MerchantWallet, error) {
	if r == nil || r.DB == nil {
		return nil, fmt.Errorf("database connection is not configured")
	}

	if merchantID <= 0 {
		return nil, fmt.Errorf("invalid merchant ID")
	}

	var wallet models.MerchantWallet

	err := r.DB.QueryRowContext(
		ctx,
		`SELECT
			id,
			merchant_id,
			currency,
			available_balance,
			reserved_balance,
			status,
			created_at,
			updated_at
		FROM merchant_wallets
		WHERE merchant_id = ?`,
		merchantID,
	).Scan(
		&wallet.ID,
		&wallet.MerchantID,
		&wallet.Currency,
		&wallet.AvailableBalance,
		&wallet.ReservedBalance,
		&wallet.Status,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("merchant wallet not found")
		}
		return nil, fmt.Errorf("failed to retrieve wallet: %w", err)
	}

	return &wallet, nil
}

// CreditWallet credits a merchant wallet after a confirmed deposit.
// The reference must be unique and stable for the payment being credited.
func (r *WalletRepository) CreditWallet(
	ctx context.Context,
	merchantID int64,
	amount string,
	reference string,
	description string,
) error {
	if r == nil || r.DB == nil {
		return fmt.Errorf("database connection is not configured")
	}

	if merchantID <= 0 {
		return fmt.Errorf("invalid merchant ID")
	}

	reference = strings.TrimSpace(reference)
	if reference == "" {
		return fmt.Errorf("transaction reference is required")
	}

	value, err := decimal.NewFromString(strings.TrimSpace(amount))
	if err != nil {
		return fmt.Errorf("invalid deposit amount: %w", err)
	}

	if !value.IsPositive() {
		return fmt.Errorf("deposit amount must be greater than zero")
	}

	// Wallet amounts are stored to six decimal places.
	if value.Exponent() < -6 {
		return fmt.Errorf("deposit amount supports a maximum of six decimal places")
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start wallet transaction: %w", err)
	}
	defer tx.Rollback()

	var walletID int64
	var currency string
	var availableBalance string
	var status string

	err = tx.QueryRowContext(
		ctx,
		`SELECT
			id,
			currency,
			available_balance,
			status
		FROM merchant_wallets
		WHERE merchant_id = ?
		FOR UPDATE`,
		merchantID,
	).Scan(
		&walletID,
		&currency,
		&availableBalance,
		&status,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("merchant wallet not found")
		}
		return fmt.Errorf("failed to lock merchant wallet: %w", err)
	}

	if status != "active" {
		return fmt.Errorf("merchant wallet is not active")
	}

	if currency != "KES" {
		return fmt.Errorf("unsupported wallet currency: %s", currency)
	}

	// Check whether this payment reference was already credited.
	var existingMerchantID int64
	var existingWalletID int64
	var existingType string
	var existingAmount string
	var existingCurrency string

	err = tx.QueryRowContext(
		ctx,
		`SELECT
			merchant_id,
			wallet_id,
			transaction_type,
			amount,
			currency
		FROM merchant_wallet_transactions
		WHERE reference = ?`,
		reference,
	).Scan(
		&existingMerchantID,
		&existingWalletID,
		&existingType,
		&existingAmount,
		&existingCurrency,
	)

	if err == nil {
		existingValue, parseErr := decimal.NewFromString(existingAmount)
		if parseErr != nil {
			return fmt.Errorf("existing transaction has an invalid amount")
		}

		if existingMerchantID == merchantID &&
			existingWalletID == walletID &&
			existingType == "deposit" &&
			existingValue.Equal(value) &&
			existingCurrency == currency {
			return tx.Commit()
		}

		return fmt.Errorf("transaction reference already exists with different details")
	}

	if err != sql.ErrNoRows {
		return fmt.Errorf("failed to check transaction reference: %w", err)
	}

	currentBalance, err := decimal.NewFromString(availableBalance)
	if err != nil {
		return fmt.Errorf("invalid wallet balance: %w", err)
	}

	newBalance := currentBalance.Add(value)

	_, err = tx.ExecContext(
		ctx,
		`UPDATE merchant_wallets
		SET available_balance = ?
		WHERE id = ?`,
		newBalance.StringFixed(6),
		walletID,
	)
	if err != nil {
		return fmt.Errorf("failed to update wallet balance: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO merchant_wallet_transactions
		(
			merchant_id,
			wallet_id,
			transaction_type,
			amount,
			currency,
			reference,
			description,
			status
		)
		VALUES (?, ?, 'deposit', ?, ?, ?, NULLIF(?, ''), 'completed')`,
		merchantID,
		walletID,
		value.StringFixed(6),
		currency,
		reference,
		description,
	)
	if err != nil {
		return fmt.Errorf("failed to record deposit transaction: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit wallet deposit: %w", err)
	}

	return nil
}
