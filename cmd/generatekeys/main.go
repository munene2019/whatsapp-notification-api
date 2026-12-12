//go:build devseed

// Development only.
// Run with: go run -tags devseed ./cmd/generatekeys

package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"whatsapp-notification-api/config"
	"whatsapp-notification-api/repositories"
)

func main() {
	cfg := config.LoadConfig()

	db, err := config.ConnectMySQL(cfg)
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}
	defer db.Close()

	repo := repositories.NewMerchantRepository(db)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	merchantIDs := []int64{1, 6}

	// Verify both merchants exist before generating keys.
	for _, id := range merchantIDs {
		merchant, err := repo.GetMerchantByID(ctx, id)
		if err != nil {
			log.Fatalf("Merchant %d not found: %v", id, err)
		}

		if merchant.Status != "active" {
			log.Fatalf("Merchant %d is not active", id)
		}
	}

	fmt.Println("\nGenerating development API keys...")
	fmt.Println("------------------------------------")

	for _, id := range merchantIDs {
		merchant, err := repo.GetMerchantByID(ctx, id)
		if err != nil {
			log.Fatalf("Failed to retrieve merchant %d: %v", id, err)
		}

		apiKey, err := repo.GenerateAPIKey(ctx, id)
		if err != nil {
			log.Fatalf("Failed to generate key for merchant %d: %v", id, err)
		}

		fmt.Printf("\nMerchant ID: %d\n", id)
		fmt.Printf("Business:    %s\n", merchant.BusinessName)
		fmt.Printf("API Key:     %s\n", apiKey)
	}

	fmt.Println("\n------------------------------------")
	fmt.Println("Save both API keys securely.")
	fmt.Println("They will not be displayed again.")
}
