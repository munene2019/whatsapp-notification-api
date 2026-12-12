//go:build devseed

package main

import (
	"context"
	"log"
	"os"
	"time"

	"whatsapp-notification-api/config"
	"whatsapp-notification-api/repositories"
	"whatsapp-notification-api/services"
)

func main() {
	cfg := config.LoadConfig()

	if os.Getenv("WA_TEST_TOKEN") == "" {
		log.Fatal("WA_TEST_TOKEN is not set in .env")
	}

	db, err := config.ConnectMySQL(cfg)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	service := services.NewMetaSignupService(
		cfg,
		repositories.NewMerchantRepository(db),
		repositories.NewWhatsAppAccountRepository(db),
	)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	if err := service.SeedTestAccount(ctx, 1); err != nil {
		log.Fatalf("Failed to seed WhatsApp account: %v", err)
	}

	log.Println("Development WhatsApp account updated successfully.")
}
