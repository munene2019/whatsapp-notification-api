package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"whatsapp-notification-api/config"
	"whatsapp-notification-api/repositories"
)

func main() {
	// Load the existing local application configuration.
	cfg := config.LoadConfig()

	db, err := config.ConnectMySQL(cfg)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const merchantID int64 = 1
	const amount = "100.00"

	// Unique references prevent collisions with existing transactions.
	testID := fmt.Sprintf("wallet-refund-test-%d", time.Now().UnixNano())
	reservationRef := testID + "-reservation"
	releaseRef := testID + "-release"

	var originalAvailable string
	var originalReserved string

	err = db.QueryRowContext(ctx,
		`SELECT available_balance, reserved_balance
		 FROM merchant_wallets
		 WHERE merchant_id = ? AND status = 'active'`,
		merchantID,
	).Scan(&originalAvailable, &originalReserved)
	if err != nil {
		log.Fatalf("Could not read merchant wallet: %v", err)
	}

	fmt.Println("Starting wallet refund test")
	fmt.Println("Merchant:", merchantID)
	fmt.Println("Original available balance:", originalAvailable)
	fmt.Println("Original reserved balance:", originalReserved)

	if originalReserved != "0.000000" {
		log.Fatal("Wallet already has reserved funds. Test stopped safely.")
	}

	wallet := repositories.NewWalletRepository(db)

	// Step 1: Reserve KES 100.
	fmt.Println("\nStep 1: Reserving KES 100...")

	err = wallet.ReserveFunds(
		ctx,
		merchantID,
		amount,
		reservationRef,
		"Local wallet refund test",
		nil,
	)
	if err != nil {
		log.Fatalf("Reservation failed: %v", err)
	}

	fmt.Println("Reservation successful.")

	// Step 2: Release the reservation.
	fmt.Println("\nStep 2: Releasing KES 100...")

	err = wallet.ReleaseFunds(
		ctx,
		merchantID,
		reservationRef,
		releaseRef,
		"Local wallet refund test",
	)
	if err != nil {
		log.Fatalf("Release failed: %v", err)
	}

	fmt.Println("Release successful.")

	// Step 3: Repeat the same release to test idempotency.
	fmt.Println("\nStep 3: Repeating the same release...")

	err = wallet.ReleaseFunds(
		ctx,
		merchantID,
		reservationRef,
		releaseRef,
		"Local wallet refund duplicate test",
	)
	if err != nil {
		log.Fatalf("Repeated release failed: %v", err)
	}

	fmt.Println("Repeated release accepted without a second refund.")

	// Step 4: Verify wallet balances.
	var finalAvailable string
	var finalReserved string

	err = db.QueryRowContext(ctx,
		`SELECT available_balance, reserved_balance
		 FROM merchant_wallets
		 WHERE merchant_id = ?`,
		merchantID,
	).Scan(&finalAvailable, &finalReserved)
	if err != nil {
		log.Fatalf("Could not verify wallet balances: %v", err)
	}

	fmt.Println("\nFinal available balance:", finalAvailable)
	fmt.Println("Final reserved balance:", finalReserved)

	// Step 5: Verify ledger records.
	var reservationStatus string
	var releaseStatus string

	err = db.QueryRowContext(ctx,
		`SELECT status
		 FROM merchant_wallet_transactions
		 WHERE reference = ?`,
		reservationRef,
	).Scan(&reservationStatus)
	if err != nil {
		log.Fatalf("Could not verify reservation ledger: %v", err)
	}

	err = db.QueryRowContext(ctx,
		`SELECT status
		 FROM merchant_wallet_transactions
		 WHERE reference = ?`,
		releaseRef,
	).Scan(&releaseStatus)
	if err != nil {
		log.Fatalf("Could not verify release ledger: %v", err)
	}

	fmt.Println("Reservation ledger status:", reservationStatus)
	fmt.Println("Release ledger status:", releaseStatus)

	// Require the original wallet balance to be restored.
	if finalAvailable != originalAvailable ||
		finalReserved != originalReserved ||
		reservationStatus != "reversed" ||
		releaseStatus != "completed" {
		fmt.Println("\nTEST FAILED: Wallet or ledger verification did not match.")
		os.Exit(1)
	}

	fmt.Println("\nSUCCESS: Reservation, refund and duplicate-release checks passed.")
	fmt.Println("Original wallet balance was restored.")
}
