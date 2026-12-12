//go:build devseed

package services

import (
	"context"
	"fmt"
	"os"
	"time"

	"whatsapp-notification-api/models"
	"whatsapp-notification-api/utils"
)

// SeedTestAccount saves Meta's test WhatsApp account to a merchant,
// standing in for Embedded Signup during development only.
func (s *MetaSignupService) SeedTestAccount(
	ctx context.Context,
	merchantID int64,
) error {
	token := os.Getenv("WA_TEST_TOKEN")
	if token == "" {
		return fmt.Errorf("WA_TEST_TOKEN is not set")
	}

	wabaID := os.Getenv("WA_TEST_WABA_ID")
	phoneID := os.Getenv("WA_TEST_PHONE_ID")

	if wabaID == "" || phoneID == "" {
		return fmt.Errorf("set WA_TEST_WABA_ID and WA_TEST_PHONE_ID")
	}

	merchant, err := s.MerchantRepo.GetMerchantByID(ctx, merchantID)
	if err != nil {
		return fmt.Errorf("merchant validation failed: %w", err)
	}

	if merchant.Status != "active" {
		return fmt.Errorf("merchant account is not active")
	}

	phone, err := s.findPhoneNumber(ctx, token, wabaID, phoneID)
	if err != nil {
		return fmt.Errorf("failed to retrieve Meta phone number: %w", err)
	}

	if err := s.subscribeAppToWABA(ctx, token, wabaID); err != nil {
		return fmt.Errorf("failed to subscribe app to WABA: %w", err)
	}

	encrypted, err := utils.EncryptToken(token)
	if err != nil {
		return fmt.Errorf("failed to encrypt test token: %w", err)
	}

	now := time.Now().UTC()
	expires := now.Add(24 * time.Hour)

	account := &models.WhatsAppAccount{
		MerchantID:           merchantID,
		WABAID:               wabaID,
		PhoneNumberID:        phone.ID,
		DisplayPhoneNumber:   phone.DisplayPhoneNumber,
		VerifiedName:         phone.VerifiedName,
		AccessTokenEncrypted: encrypted,
		TokenExpiresAt:       &expires,
		ConnectionStatus:     "connected",
		ConnectedAt:          &now,
	}

	accountID, err := s.AccountRepo.CreateOrReconnectWhatsAppAccount(
		ctx,
		account,
	)
	if err != nil {
		return fmt.Errorf("failed to save test WhatsApp account: %w", err)
	}

	fmt.Printf(
		"WhatsApp account %d updated successfully for merchant %d\n",
		accountID,
		merchantID,
	)

	return nil
}
