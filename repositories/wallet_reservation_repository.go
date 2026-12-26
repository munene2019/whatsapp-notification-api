package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// ReserveFunds moves money from available_balance to reserved_balance.
func (r *WalletRepository) ReserveFunds(
	ctx context.Context,
	merchantID int64,
	amount string,
	reference string,
	description string,
	messageHistoryID *int64,
) error {
	if r == nil || r.DB == nil {
		return fmt.Errorf("database connection is not configured")
	}
	if merchantID <= 0 {
		return fmt.Errorf("invalid merchant ID")
	}

	reference = strings.TrimSpace(reference)
	if reference == "" {
		return fmt.Errorf("reservation reference is required")
	}

	value, err := decimal.NewFromString(strings.TrimSpace(amount))
	if err != nil {
		return fmt.Errorf("invalid reservation amount: %w", err)
	}
	if !value.IsPositive() {
		return fmt.Errorf("reservation amount must be greater than zero")
	}
	if value.Exponent() < -6 {
		return fmt.Errorf("reservation amount supports a maximum of six decimal places")
	}
	if messageHistoryID != nil && *messageHistoryID <= 0 {
		return fmt.Errorf("invalid message history ID")
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start reservation transaction: %w", err)
	}
	defer tx.Rollback()

	if err := reserveFundsTx(
		ctx, tx, merchantID, value, reference, description, messageHistoryID,
	); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit wallet reservation: %w", err)
	}
	return nil
}

// reserveFundsTx reserves funds using an existing transaction.
// It deliberately does not commit or roll back the transaction.
func reserveFundsTx(
	ctx context.Context,
	tx *sql.Tx,
	merchantID int64,
	value decimal.Decimal,
	reference string,
	description string,
	messageHistoryID *int64,
) error {
	if tx == nil {
		return fmt.Errorf("database transaction is not configured")
	}

	var walletID int64
	var currency string
	var availableText string
	var reservedText string
	var status string

	err := tx.QueryRowContext(
		ctx,
		`SELECT id, currency, available_balance, reserved_balance, status
		FROM merchant_wallets
		WHERE merchant_id = ?
		FOR UPDATE`,
		merchantID,
	).Scan(
		&walletID,
		&currency,
		&availableText,
		&reservedText,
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

	var existingMerchantID int64
	var existingWalletID int64
	var existingType string
	var existingAmount string
	var existingCurrency string
	var existingStatus string

	err = tx.QueryRowContext(
		ctx,
		`SELECT merchant_id, wallet_id, transaction_type, amount, currency, status
		FROM merchant_wallet_transactions
		WHERE reference = ?`,
		reference,
	).Scan(
		&existingMerchantID,
		&existingWalletID,
		&existingType,
		&existingAmount,
		&existingCurrency,
		&existingStatus,
	)

	if err == nil {
		existingValue, parseErr := decimal.NewFromString(existingAmount)
		if parseErr != nil {
			return fmt.Errorf("existing reservation has an invalid amount")
		}

		if existingMerchantID == merchantID &&
			existingWalletID == walletID &&
			existingType == "reservation" &&
			existingValue.Equal(value) &&
			existingCurrency == currency &&
			existingStatus == "completed" {
			return nil
		}
		return fmt.Errorf("reservation reference already exists with different details")
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("failed to check reservation reference: %w", err)
	}

	available, err := decimal.NewFromString(availableText)
	if err != nil {
		return fmt.Errorf("invalid available wallet balance: %w", err)
	}
	reserved, err := decimal.NewFromString(reservedText)
	if err != nil {
		return fmt.Errorf("invalid reserved wallet balance: %w", err)
	}

	if available.LessThan(value) {
		return fmt.Errorf(
			"insufficient wallet balance: available %s KES, required %s KES",
			available.StringFixed(6),
			value.StringFixed(6),
		)
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE merchant_wallets
		SET available_balance = ?, reserved_balance = ?
		WHERE id = ?`,
		available.Sub(value).StringFixed(6),
		reserved.Add(value).StringFixed(6),
		walletID,
	)
	if err != nil {
		return fmt.Errorf("failed to update wallet balances: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO merchant_wallet_transactions
		(
			merchant_id, wallet_id, message_history_id,
			transaction_type, amount, currency, reference,
			description, status
		)
		VALUES (?, ?, ?, 'reservation', ?, ?, ?, NULLIF(?, ''), 'completed')`,
		merchantID,
		walletID,
		messageHistoryID,
		value.StringFixed(6),
		currency,
		reference,
		description,
	)
	if err != nil {
		return fmt.Errorf("failed to record wallet reservation: %w", err)
	}

	return nil
}

// ReleaseFunds returns a reservation to available_balance.
func (r *WalletRepository) ReleaseFunds(
	ctx context.Context,
	merchantID int64,
	reservationReference string,
	releaseReference string,
	description string,
) error {
	if r == nil || r.DB == nil {
		return fmt.Errorf("database connection is not configured")
	}
	if merchantID <= 0 {
		return fmt.Errorf("invalid merchant ID")
	}

	reservationReference = strings.TrimSpace(reservationReference)
	releaseReference = strings.TrimSpace(releaseReference)

	if reservationReference == "" || releaseReference == "" {
		return fmt.Errorf("reservation and release references are required")
	}
	if reservationReference == releaseReference {
		return fmt.Errorf("release reference must differ from reservation reference")
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start release transaction: %w", err)
	}
	defer tx.Rollback()

	if err := releaseFundsTx(
		ctx, tx, merchantID, reservationReference, releaseReference, description,
	); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit wallet release: %w", err)
	}
	return nil
}

// releaseFundsTx releases a reservation using an existing transaction.
// It deliberately does not commit or roll back the transaction.
func releaseFundsTx(
	ctx context.Context,
	tx *sql.Tx,
	merchantID int64,
	reservationReference string,
	releaseReference string,
	description string,
) error {
	if tx == nil {
		return fmt.Errorf("database transaction is not configured")
	}

	var walletID int64
	var currency string
	var availableText string
	var reservedText string
	var walletStatus string

	err := tx.QueryRowContext(
		ctx,
		`SELECT id, currency, available_balance, reserved_balance, status
		FROM merchant_wallets
		WHERE merchant_id = ?
		FOR UPDATE`,
		merchantID,
	).Scan(
		&walletID,
		&currency,
		&availableText,
		&reservedText,
		&walletStatus,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("merchant wallet not found")
		}
		return fmt.Errorf("failed to lock merchant wallet: %w", err)
	}

	if walletStatus != "active" {
		return fmt.Errorf("merchant wallet is not active")
	}
	if currency != "KES" {
		return fmt.Errorf("unsupported wallet currency: %s", currency)
	}

	var reservationMerchantID int64
	var reservationWalletID int64
	var reservationHistoryID sql.NullInt64
	var reservationAmountText string
	var reservationCurrency string
	var reservationStatus string

	err = tx.QueryRowContext(
		ctx,
		`SELECT merchant_id, wallet_id, message_history_id, amount, currency, status
		FROM merchant_wallet_transactions
		WHERE reference = ? AND transaction_type = 'reservation'
		FOR UPDATE`,
		reservationReference,
	).Scan(
		&reservationMerchantID,
		&reservationWalletID,
		&reservationHistoryID,
		&reservationAmountText,
		&reservationCurrency,
		&reservationStatus,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("reservation not found")
		}
		return fmt.Errorf("failed to retrieve reservation: %w", err)
	}

	if reservationMerchantID != merchantID || reservationWalletID != walletID {
		return fmt.Errorf("reservation does not belong to this merchant wallet")
	}

	amount, err := decimal.NewFromString(reservationAmountText)
	if err != nil || !amount.IsPositive() {
		return fmt.Errorf("reservation has an invalid amount")
	}
	if reservationCurrency != currency {
		return fmt.Errorf("reservation currency does not match wallet currency")
	}

	var existingMerchantID int64
	var existingWalletID int64
	var existingType string
	var existingAmountText string
	var existingCurrency string
	var existingStatus string

	err = tx.QueryRowContext(
		ctx,
		`SELECT merchant_id, wallet_id, transaction_type, amount, currency, status
		FROM merchant_wallet_transactions
		WHERE reference = ?`,
		releaseReference,
	).Scan(
		&existingMerchantID,
		&existingWalletID,
		&existingType,
		&existingAmountText,
		&existingCurrency,
		&existingStatus,
	)

	if err == nil {
		existingAmount, parseErr := decimal.NewFromString(existingAmountText)
		if parseErr == nil &&
			existingMerchantID == merchantID &&
			existingWalletID == walletID &&
			existingType == "release" &&
			existingAmount.Equal(amount) &&
			existingCurrency == currency &&
			existingStatus == "completed" {
			return nil
		}
		return fmt.Errorf("release reference already exists with different details")
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("failed to check release reference: %w", err)
	}

	if reservationStatus != "completed" {
		return fmt.Errorf("reservation has already been released or reversed")
	}

	available, err := decimal.NewFromString(availableText)
	if err != nil {
		return fmt.Errorf("invalid available wallet balance: %w", err)
	}
	reserved, err := decimal.NewFromString(reservedText)
	if err != nil {
		return fmt.Errorf("invalid reserved wallet balance: %w", err)
	}
	if reserved.LessThan(amount) {
		return fmt.Errorf("reserved wallet balance is lower than the reservation amount")
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE merchant_wallets
		SET available_balance = ?, reserved_balance = ?
		WHERE id = ?`,
		available.Add(amount).StringFixed(6),
		reserved.Sub(amount).StringFixed(6),
		walletID,
	)
	if err != nil {
		return fmt.Errorf("failed to update wallet balances: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO merchant_wallet_transactions
		(
			merchant_id, wallet_id, message_history_id,
			transaction_type, amount, currency, reference,
			description, status
		)
		VALUES (?, ?, ?, 'release', ?, ?, ?, NULLIF(?, ''), 'completed')`,
		merchantID,
		walletID,
		nullInt64Pointer(reservationHistoryID),
		amount.StringFixed(6),
		currency,
		releaseReference,
		description,
	)
	if err != nil {
		return fmt.Errorf("failed to record wallet release: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE merchant_wallet_transactions
		SET status = 'reversed'
		WHERE reference = ?
			AND merchant_id = ?
			AND transaction_type = 'reservation'
			AND status = 'completed'`,
		reservationReference,
		merchantID,
	)
	if err != nil {
		return fmt.Errorf("failed to mark reservation as reversed: %w", err)
	}

	return nil
}

func nullInt64Pointer(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}
