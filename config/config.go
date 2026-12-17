package config

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

type Config struct {
	Port               string
	WhatsAppToken      string
	PhoneNumberID      string
	WhatsAppAPIVersion string

	// Meta Embedded Signup configuration
	MetaAppID                  string
	MetaAppSecret              string
	MetaEmbeddedSignupConfigID string
	MetaGraphAPIVersion        string

	// Webhook configuration
	WebhookVerifyToken string
	WhatsAppAppSecret  string

	// Database configuration
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		fmt.Println("WARNING: .env file was not loaded:", err)
	}

	cfg := &Config{
		Port:               getEnv("PORT", "8080"),
		WhatsAppToken:      os.Getenv("WHATSAPP_ACCESS_TOKEN"),
		PhoneNumberID:      os.Getenv("WHATSAPP_PHONE_NUMBER_ID"),
		WhatsAppAPIVersion: getEnv("WHATSAPP_API_VERSION", "v25.0"),

		MetaAppID:                  os.Getenv("META_APP_ID"),
		MetaAppSecret:              os.Getenv("META_APP_SECRET"),
		MetaEmbeddedSignupConfigID: os.Getenv("META_EMBEDDED_SIGNUP_CONFIG_ID"),
		MetaGraphAPIVersion:        getEnv("META_GRAPH_API_VERSION", "v27.0"),

		WebhookVerifyToken: os.Getenv("WHATSAPP_WEBHOOK_VERIFY_TOKEN"),
		WhatsAppAppSecret:  os.Getenv("WHATSAPP_APP_SECRET"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     getEnv("DB_NAME", "whatsapp_notifications"),
	}

	// Safe Meta configuration diagnostics.
	// Never print the actual App Secret.
	fmt.Println("META APP ID loaded:", cfg.MetaAppID)
	fmt.Println("META APP SECRET loaded:", cfg.MetaAppSecret != "")
	fmt.Println("META APP SECRET length:", len(cfg.MetaAppSecret))
	fmt.Println("META GRAPH API VERSION:", cfg.MetaGraphAPIVersion)

	return cfg
}

func ConnectMySQL(cfg *Config) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=UTC",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open MySQL connection: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}

	return db, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
