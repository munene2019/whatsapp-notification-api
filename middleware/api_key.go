package middleware

import (
	"context"
	"net/http"
	"strings"

	"whatsapp-notification-api/models"
)

type contextKey string

const merchantContextKey contextKey = "authenticated_merchant"

type MerchantLookup interface {
	GetMerchantByAPIKey(
		ctx context.Context,
		apiKey string,
	) (*models.Merchant, error)
}

// APIKeyAuth authenticates requests using the X-API-Key header.
func APIKeyAuth(repo MerchantLookup) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiKey := strings.TrimSpace(r.Header.Get("X-API-Key"))

			if apiKey == "" {
				http.Error(w, "Missing API key", http.StatusUnauthorized)
				return
			}

			merchant, err := repo.GetMerchantByAPIKey(r.Context(), apiKey)
			if err != nil {
				http.Error(w, "Invalid API key", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(
				r.Context(),
				merchantContextKey,
				merchant,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetAuthenticatedMerchant retrieves the authenticated merchant.
func GetAuthenticatedMerchant(r *http.Request) (*models.Merchant, bool) {
	merchant, ok := r.Context().Value(merchantContextKey).(*models.Merchant)
	return merchant, ok && merchant != nil
}

// GetAuthenticatedMerchantID retrieves the authenticated merchant ID.
func GetAuthenticatedMerchantID(r *http.Request) (int64, bool) {
	merchant, ok := GetAuthenticatedMerchant(r)
	if !ok {
		return 0, false
	}

	return merchant.ID, true
}
