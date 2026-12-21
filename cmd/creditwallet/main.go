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
	const (
		merchantID int64 = 1
		amount           = "100000.000000"
	)

	cfg := config.LoadConfig()

	db, err := config.ConnectMySQL(cfg)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	walletRepository := repositories.NewWalletRepository(db)

	reference := fmt.Sprintf(
		"dev-wallet-credit-merchant-%d-%d",
		merchantID,
		time.Now().UnixNano(),
	)

	description := "Development test wallet funding"

	if err := walletRepository.CreditWallet(
		ctx,
		merchantID,
		amount,
		reference,
		description,
	); err != nil {
		log.Fatalf("Wallet credit failed: %v", err)
	}

	wallet, err := walletRepository.GetWallet(ctx, merchantID)
	if err != nil {
		log.Fatalf("Credit succeeded, but wallet balance retrieval failed: %v", err)
	}

	fmt.Println("Wallet credit completed successfully.")
	fmt.Printf("Merchant ID:       %d\n", merchantID)
	fmt.Printf("Amount credited:   KES %s\n", amount)
	fmt.Printf("Available balance: KES %s\n", wallet.AvailableBalance)
	fmt.Printf("Reserved balance:  KES %s\n", wallet.ReservedBalance)
	fmt.Printf("Reference:         %s\n", reference)

	_ = os.Stdout.Sync()
}
