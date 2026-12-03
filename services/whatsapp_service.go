package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"whatsapp-notification-api/config"
	"whatsapp-notification-api/models"
	"whatsapp-notification-api/repositories"
	"whatsapp-notification-api/utils"
)

type WhatsAppService struct {
	config      *config.Config
	accountRepo *repositories.WhatsAppAccountRepository
	httpClient  *http.Client
}

func NewWhatsAppService(
	cfg *config.Config,
	accountRepo *repositories.WhatsAppAccountRepository,
) *WhatsAppService {
	return &WhatsAppService{
		config:      cfg,
		accountRepo: accountRepo,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *WhatsAppService) SendMessage(
	ctx context.Context,
	request models.SendRequest,
) (*models.WhatsAppResponse, error) {

	// Validate recipient phone number.
	to := strings.TrimSpace(request.To)

	validPhone := regexp.MustCompile(`^[1-9][0-9]{7,14}$`)
	if !validPhone.MatchString(to) {
		return nil, fmt.Errorf(
			"invalid phone number: use international format without +, e.g. 254712345678",
		)
	}

	// Validate account ID.
	if request.WhatsAppAccountID <= 0 {
		return nil, fmt.Errorf("a valid WhatsApp account ID is required")
	}

	// Validate template details.
	templateName := strings.TrimSpace(request.Template.Name)
	if templateName == "" {
		return nil, fmt.Errorf("template name is required")
	}

	language := strings.TrimSpace(request.Template.Language.Code)
	if language == "" {
		return nil, fmt.Errorf("template language code is required")
	}

	// Ensure the account repository is configured.
	if s.accountRepo == nil {
		return nil, fmt.Errorf("WhatsApp account repository is not configured")
	}

	// Retrieve the merchant's WhatsApp account.
	account, err := s.accountRepo.GetWhatsAppAccountByID(
		ctx,
		request.WhatsAppAccountID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve WhatsApp account: %w", err)
	}

	if account == nil {
		return nil, fmt.Errorf("WhatsApp account not found")
	}

	// Check account connection status.
	if !strings.EqualFold(
		strings.TrimSpace(account.ConnectionStatus),
		"connected",
	) {
		return nil, fmt.Errorf(
			"WhatsApp account %d is not connected",
			request.WhatsAppAccountID,
		)
	}

	// Check whether the access token has expired.
	if account.TokenExpiresAt != nil &&
		!time.Now().Before(*account.TokenExpiresAt) {
		return nil, fmt.Errorf(
			"WhatsApp access token for account %d has expired; reconnect the account",
			request.WhatsAppAccountID,
		)
	}

	// Validate the stored encrypted access token.
	if strings.TrimSpace(account.AccessTokenEncrypted) == "" {
		return nil, fmt.Errorf("WhatsApp access token is missing for this account")
	}

	// Decrypt the merchant's access token.
	accessToken, err := utils.DecryptToken(account.AccessTokenEncrypted)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt WhatsApp access token: %w", err)
	}

	if strings.TrimSpace(accessToken) == "" {
		return nil, fmt.Errorf("decrypted WhatsApp access token is empty")
	}

	// Get the merchant's phone number ID.
	phoneNumberID := strings.TrimSpace(account.PhoneNumberID)
	if phoneNumberID == "" {
		return nil, fmt.Errorf("WhatsApp phone number ID is missing for this account")
	}

	// Validate configuration.
	if s.config == nil {
		return nil, fmt.Errorf("WhatsApp service configuration is missing")
	}

	apiVersion := strings.TrimSpace(s.config.WhatsAppAPIVersion)
	if apiVersion == "" {
		apiVersion = "v25.0"
	}

	// Build the endpoint using this merchant's phone number ID.
	endpoint := fmt.Sprintf(
		"https://graph.facebook.com/%s/%s/messages",
		apiVersion,
		phoneNumberID,
	)

	// Construct Meta WhatsApp payload.
	payload := models.WhatsAppPayload{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             "template",
		Template: models.Template{
			Name: templateName,
			Language: models.Language{
				Code: language,
			},
		},
	}

	// Convert payload to JSON.
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to encode WhatsApp payload: %w", err)
	}

	// Create HTTP request with context.
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewBuffer(jsonPayload),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create WhatsApp request: %w", err)
	}

	// Use this merchant's decrypted access token.
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	// Send request to Meta.
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to WhatsApp API: %w", err)
	}
	defer resp.Body.Close()

	// Read Meta response.
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read WhatsApp response: %w", err)
	}

	// Handle unsuccessful responses.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"WhatsApp API returned HTTP %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	// Decode successful response.
	var result models.WhatsAppResponse

	if err := json.Unmarshal(responseBody, &result); err != nil {
		return nil, fmt.Errorf("failed to decode WhatsApp response: %w", err)
	}

	return &result, nil
}
