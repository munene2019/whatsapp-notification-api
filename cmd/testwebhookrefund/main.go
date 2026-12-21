package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"whatsapp-notification-api/config"
	"whatsapp-notification-api/repositories"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.LoadConfig()

	db, err := config.ConnectMySQL(cfg)
	if err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	const merchantID int64 = 1
	const whatsappAccountID int64 = 1
	const amount = "100.00"
	const recipient = "254700000001"

	testID := fmt.Sprintf("webhook-failed-test-%d", time.Now().UnixNano())
	providerMessageID := testID
	reservationRef := testID + "-reservation"

	// Confirm that WhatsApp account 1 belongs to merchant 1.
	var accountCount int
	err = db.QueryRowContext(ctx,
		`SELECT COUNT(*)
		 FROM whatsapp_accounts
		 WHERE id = ? AND merchant_id = ?`,
		whatsappAccountID,
		merchantID,
	).Scan(&accountCount)
	if err != nil {
		return fmt.Errorf("could not verify WhatsApp account: %w", err)
	}
	if accountCount != 1 {
		return fmt.Errorf("WhatsApp account %d does not belong to merchant %d",
			whatsappAccountID, merchantID)
	}

	// Read the original wallet balances.
	var originalAvailable string
	var originalReserved string

	err = db.QueryRowContext(ctx,
		`SELECT available_balance, reserved_balance
		 FROM merchant_wallets
		 WHERE merchant_id = ? AND status = 'active'`,
		merchantID,
	).Scan(&originalAvailable, &originalReserved)
	if err != nil {
		return fmt.Errorf("could not read merchant wallet: %w", err)
	}

	fmt.Println("Starting failed-webhook billing test")
	fmt.Println("Merchant:", merchantID)
	fmt.Println("WhatsApp account:", whatsappAccountID)
	fmt.Println("Original available balance:", originalAvailable)
	fmt.Println("Original reserved balance:", originalReserved)

	if originalReserved != "0.000000" {
		return fmt.Errorf("wallet already has reserved funds; test stopped safely")
	}

	// Create a local test message-history record.
	// No WhatsApp message is sent.
	result, err := db.ExecContext(ctx,
		`INSERT INTO message_history
		(
			recipient,
			message_type,
			delivery_mode,
			submitted_at,
			sent_at,
			provider_message_id,
			status,
			whatsapp_account_id
		)
		VALUES (?, 'template', 'immediate',
		        CURRENT_TIMESTAMP(6), CURRENT_TIMESTAMP(6),
		        ?, 'sent', ?)`,
		recipient,
		providerMessageID,
		whatsappAccountID,
	)
	if err != nil {
		return fmt.Errorf("could not create test message history: %w", err)
	}

	historyID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("could not retrieve test message history ID: %w", err)
	}

	fmt.Println("\nTest message history created.")
	fmt.Println("Message history ID:", historyID)
	fmt.Println("Provider message ID:", providerMessageID)

	// Reserve KES 100 against this specific message.
	wallet := repositories.NewWalletRepository(db)

	fmt.Println("\nStep 1: Reserving KES 100...")

	err = wallet.ReserveFunds(
		ctx,
		merchantID,
		amount,
		reservationRef,
		"Failed webhook billing test",
		&historyID,
	)
	if err != nil {
		return fmt.Errorf("wallet reservation failed: %w", err)
	}

	fmt.Println("Reservation successful.")

	// Process the first failed webhook.
	scheduledRepo := repositories.NewScheduledRepository(db)
	eventTime := time.Now().UTC()

	fmt.Println("\nStep 2: Processing first failed webhook...")

	err = scheduledRepo.ProcessWebhookStatus(
		ctx,
		providerMessageID,
		"failed",
		eventTime,
		"Simulated failure for local billing test",
		recipient,
		nil,
	)
	if err != nil {
		return fmt.Errorf("first failed webhook processing failed: %w", err)
	}

	fmt.Println("First failed webhook processed.")

	// Process the same failed webhook again.
	fmt.Println("\nStep 3: Processing duplicate failed webhook...")

	err = scheduledRepo.ProcessWebhookStatus(
		ctx,
		providerMessageID,
		"failed",
		eventTime,
		"Simulated duplicate failure event",
		recipient,
		nil,
	)
	if err != nil {
		return fmt.Errorf("duplicate failed webhook processing failed: %w", err)
	}

	fmt.Println("Duplicate webhook processed.")

	// Verify final wallet balances.
	var finalAvailable string
	var finalReserved string

	err = db.QueryRowContext(ctx,
		`SELECT available_balance, reserved_balance
		 FROM merchant_wallets
		 WHERE merchant_id = ?`,
		merchantID,
	).Scan(&finalAvailable, &finalReserved)
	if err != nil {
		return fmt.Errorf("could not verify final wallet balances: %w", err)
	}

	// Verify message status.
	var messageStatus string

	err = db.QueryRowContext(ctx,
		`SELECT status
		 FROM message_history
		 WHERE id = ?`,
		historyID,
	).Scan(&messageStatus)
	if err != nil {
		return fmt.Errorf("could not verify message status: %w", err)
	}

	// Verify reservation ledger status.
	var reservationStatus string

	err = db.QueryRowContext(ctx,
		`SELECT status
		 FROM merchant_wallet_transactions
		 WHERE message_history_id = ?
		   AND transaction_type = 'reservation'`,
		historyID,
	).Scan(&reservationStatus)
	if err != nil {
		return fmt.Errorf("could not verify reservation ledger: %w", err)
	}

	// Verify exactly one completed release exists.
	var releaseCount int

	err = db.QueryRowContext(ctx,
		`SELECT COUNT(*)
		 FROM merchant_wallet_transactions
		 WHERE message_history_id = ?
		   AND transaction_type = 'release'
		   AND reference = ?
		   AND status = 'completed'`,
		historyID,
		fmt.Sprintf("message-release-%d", historyID),
	).Scan(&releaseCount)
	if err != nil {
		return fmt.Errorf("could not verify release ledger: %w", err)
	}

	fmt.Println("\n========== TEST RESULTS ==========")
	fmt.Println("Message history ID:", historyID)
	fmt.Println("Message status:", messageStatus)
	fmt.Println("Original available balance:", originalAvailable)
	fmt.Println("Final available balance:", finalAvailable)
	fmt.Println("Original reserved balance:", originalReserved)
	fmt.Println("Final reserved balance:", finalReserved)
	fmt.Println("Reservation ledger status:", reservationStatus)
	fmt.Println("Completed release entries:", releaseCount)

	// Verify that the original wallet balances were restored.
	if finalAvailable != originalAvailable {
		return fmt.Errorf("available balance was not restored")
	}

	if finalReserved != originalReserved {
		return fmt.Errorf("reserved balance was not restored")
	}

	if messageStatus != "failed" {
		return fmt.Errorf("expected message status failed, got %s", messageStatus)
	}

	if reservationStatus != "reversed" {
		return fmt.Errorf("expected reservation status reversed, got %s",
			reservationStatus)
	}

	if releaseCount != 1 {
		return fmt.Errorf("expected exactly one release entry, got %d",
			releaseCount)
	}

	fmt.Println("\nSUCCESS: Failed webhook refunded the reservation.")
	fmt.Println("SUCCESS: Duplicate failed webhook did not issue another refund.")
	fmt.Println("SUCCESS: Wallet balances were restored.")

	return nil
}

// Keep this import explicitly checked during compilation.
var _ *sql.DB
