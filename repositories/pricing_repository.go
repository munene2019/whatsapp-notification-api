package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

var ErrPriceNotConfigured = errors.New("no applicable message price configured")

type PricingRepository struct {
	DB *sql.DB
}

type MessagePrice struct {
	Amount   decimal.Decimal
	Currency string
	Category string
	Source   string
}

func NewPricingRepository(db *sql.DB) *PricingRepository {
	return &PricingRepository{
		DB: db,
	}
}

// GetMessagePrice returns the applicable KES price for a message.
// Merchant-specific pricing takes precedence over platform pricing.
func (r *PricingRepository) GetMessagePrice(
	ctx context.Context,
	merchantID int64,
	category string,
) (*MessagePrice, error) {
	if r == nil || r.DB == nil {
		return nil, fmt.Errorf("database connection is not configured")
	}

	if merchantID <= 0 {
		return nil, fmt.Errorf("invalid merchant ID")
	}

	category = strings.ToUpper(strings.TrimSpace(category))
	if category == "" {
		return nil, fmt.Errorf("pricing category is required")
	}

	price, err := r.getMerchantPrice(ctx, merchantID, category)
	if err == nil {
		return price, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	price, err = r.getPlatformPrice(ctx, category)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf(
				"%w: category=%s, currency=KES",
				ErrPriceNotConfigured,
				category,
			)
		}

		return nil, err
	}

	return price, nil
}

func (r *PricingRepository) getMerchantPrice(
	ctx context.Context,
	merchantID int64,
	category string,
) (*MessagePrice, error) {
	var amountText string

	err := r.DB.QueryRowContext(
		ctx,
		`SELECT price_per_message
		FROM merchant_pricing
		WHERE merchant_id = ?
			AND currency = 'KES'
			AND pricing_category = ?
			AND status = 'active'
			AND effective_from <= CURRENT_TIMESTAMP
			AND (
				effective_until IS NULL
				OR effective_until > CURRENT_TIMESTAMP
			)
		ORDER BY effective_from DESC, id DESC
		LIMIT 1`,
		merchantID,
		category,
	).Scan(&amountText)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}

		return nil, fmt.Errorf(
			"failed to retrieve merchant pricing: %w",
			err,
		)
	}

	amount, err := decimal.NewFromString(amountText)
	if err != nil {
		return nil, fmt.Errorf(
			"invalid merchant message price: %w",
			err,
		)
	}

	if !amount.IsPositive() {
		return nil, fmt.Errorf(
			"merchant message price must be greater than zero",
		)
	}

	return &MessagePrice{
		Amount:   amount,
		Currency: "KES",
		Category: category,
		Source:   "merchant",
	}, nil
}

func (r *PricingRepository) getPlatformPrice(
	ctx context.Context,
	category string,
) (*MessagePrice, error) {
	var amountText string

	err := r.DB.QueryRowContext(
		ctx,
		`SELECT price_per_message
		FROM platform_pricing
		WHERE currency = 'KES'
			AND pricing_category = ?
			AND status = 'active'
			AND effective_from <= CURRENT_TIMESTAMP
			AND (
				effective_until IS NULL
				OR effective_until > CURRENT_TIMESTAMP
			)
		ORDER BY effective_from DESC, id DESC
		LIMIT 1`,
		category,
	).Scan(&amountText)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}

		return nil, fmt.Errorf(
			"failed to retrieve platform pricing: %w",
			err,
		)
	}

	amount, err := decimal.NewFromString(amountText)
	if err != nil {
		return nil, fmt.Errorf(
			"invalid platform message price: %w",
			err,
		)
	}

	if !amount.IsPositive() {
		return nil, fmt.Errorf(
			"platform message price must be greater than zero",
		)
	}

	return &MessagePrice{
		Amount:   amount,
		Currency: "KES",
		Category: category,
		Source:   "platform",
	}, nil
}
