package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"whatsapp-notification-api/config"
	"whatsapp-notification-api/models"
	"whatsapp-notification-api/repositories"
	"whatsapp-notification-api/utils"
)

type MetaSignupService struct {
	Config       *config.Config
	MerchantRepo *repositories.MerchantRepository
	AccountRepo  *repositories.WhatsAppAccountRepository
	HTTPClient   *http.Client
}

type MetaSignupRequest struct {
	MerchantID     int64  `json:"merchant_id"`
	Code           string `json:"code"`
	WABAID         string `json:"waba_id"`
	PhoneNumberID  string `json:"phone_number_id"`
	MetaBusinessID string `json:"meta_business_id,omitempty"`
}

type MetaTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

type MetaPhoneResponse struct {
	ID                 string `json:"id"`
	DisplayPhoneNumber string `json:"display_phone_number"`
	VerifiedName       string `json:"verified_name"`
}

type MetaPhoneNumbersResponse struct {
	Data []MetaPhoneResponse `json:"data"`
}

type MetaDebugTokenResponse struct {
	Data struct {
		GranularScopes []struct {
			Scope     string   `json:"scope"`
			TargetIDs []string `json:"target_ids"`
		} `json:"granular_scopes"`
	} `json:"data"`
}

type MetaAPIError struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    int    `json:"code"`
	} `json:"error"`
}

func NewMetaSignupService(
	cfg *config.Config,
	merchantRepo *repositories.MerchantRepository,
	accountRepo *repositories.WhatsAppAccountRepository,
) *MetaSignupService {
	return &MetaSignupService{
		Config:       cfg,
		MerchantRepo: merchantRepo,
		AccountRepo:  accountRepo,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *MetaSignupService) ConnectMerchantWhatsApp(
	ctx context.Context,
	req MetaSignupRequest,
) (*models.WhatsAppAccount, error) {

	// Validate the request.
	if req.MerchantID <= 0 {
		return nil, fmt.Errorf("valid merchant ID is required")
	}

	req.Code = strings.TrimSpace(req.Code)
	req.WABAID = strings.TrimSpace(req.WABAID)
	req.PhoneNumberID = strings.TrimSpace(req.PhoneNumberID)
	req.MetaBusinessID = strings.TrimSpace(req.MetaBusinessID)

	if req.Code == "" {
		return nil, fmt.Errorf("Meta authorization code is required")
	}

	// WABA ID and phone number ID are optional here. If the browser
	// did not receive them, they are looked up from the token below.

	if s.Config.MetaAppID == "" || s.Config.MetaAppSecret == "" {
		return nil, fmt.Errorf("Meta app ID or app secret is missing")
	}

	if s.Config.MetaGraphAPIVersion == "" {
		return nil, fmt.Errorf("Meta Graph API version is missing")
	}

	// Confirm that the merchant exists and is active.
	merchant, err := s.MerchantRepo.GetMerchantByID(ctx, req.MerchantID)
	if err != nil {
		return nil, fmt.Errorf("merchant validation failed: %w", err)
	}

	if merchant.Status != "active" {
		return nil, fmt.Errorf("merchant account is not active")
	}

	// Exchange the authorization code for an access token.
	tokenResponse, err := s.exchangeAuthorizationCode(ctx, req.Code)
	if err != nil {
		return nil, err
	}

	if req.WABAID == "" {
		req.WABAID, err = s.findSharedWABA(ctx, tokenResponse.AccessToken)
		if err != nil {
			return nil, err
		}
	}

	// Find the phone number, or verify the supplied one belongs to the WABA.
	phoneDetails, err := s.findPhoneNumber(
		ctx,
		tokenResponse.AccessToken,
		req.WABAID,
		req.PhoneNumberID,
	)
	if err != nil {
		return nil, err
	}

	req.PhoneNumberID = phoneDetails.ID

	// Subscribe the application to the merchant's WABA webhooks.
	if err := s.subscribeAppToWABA(
		ctx,
		tokenResponse.AccessToken,
		req.WABAID,
	); err != nil {
		return nil, err
	}

	// Encrypt the access token before saving it.
	encryptedToken, err := utils.EncryptToken(tokenResponse.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt Meta access token: %w", err)
	}

	var expiresAt *time.Time

	if tokenResponse.ExpiresIn > 0 {
		expiry := time.Now().UTC().Add(
			time.Duration(tokenResponse.ExpiresIn) * time.Second,
		)
		expiresAt = &expiry
	}

	now := time.Now().UTC()

	account := &models.WhatsAppAccount{
		MerchantID:           req.MerchantID,
		MetaBusinessID:       req.MetaBusinessID,
		WABAID:               req.WABAID,
		PhoneNumberID:        req.PhoneNumberID,
		DisplayPhoneNumber:   phoneDetails.DisplayPhoneNumber,
		VerifiedName:         phoneDetails.VerifiedName,
		AccessTokenEncrypted: encryptedToken,
		TokenExpiresAt:       expiresAt,
		ConnectionStatus:     "connected",
		ConnectedAt:          &now,
	}

	// Create a new account or reconnect an existing account
	// belonging to the same merchant.
	accountID, err := s.AccountRepo.CreateOrReconnectWhatsAppAccount(
		ctx,
		account,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to save merchant WhatsApp account: %w", err)
	}

	account.ID = accountID

	return account, nil
}

// do sends a request. It strips the URL from transport errors, because
// the URL can contain the app secret or an access token.
func (s *MetaSignupService) do(req *http.Request) (*http.Response, error) {
	resp, err := s.HTTPClient.Do(req)

	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return nil, urlErr.Err
	}

	return resp, err
}

func (s *MetaSignupService) exchangeAuthorizationCode(
	ctx context.Context,
	code string,
) (*MetaTokenResponse, error) {

	endpoint := fmt.Sprintf(
		"https://graph.facebook.com/%s/oauth/access_token",
		s.Config.MetaGraphAPIVersion,
	)

	params := url.Values{}
	params.Set("client_id", s.Config.MetaAppID)
	params.Set("client_secret", s.Config.MetaAppSecret)
	params.Set("code", code)

	// Codes from the JavaScript SDK popup need an empty redirect_uri.
	params.Set("redirect_uri", "")

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint+"?"+params.Encode(),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create Meta token request")
	}

	resp, err := s.do(req)
	if err != nil {
		return nil, fmt.Errorf("Meta token exchange failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, readMetaAPIError(resp)
	}

	var tokenResponse MetaTokenResponse

	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return nil, fmt.Errorf("failed to decode Meta token response: %w", err)
	}

	if tokenResponse.AccessToken == "" {
		return nil, fmt.Errorf("Meta returned an empty access token")
	}

	return &tokenResponse, nil
}

// findSharedWABA reads which WhatsApp Business Account the token was
// granted access to.
func (s *MetaSignupService) findSharedWABA(
	ctx context.Context,
	accessToken string,
) (string, error) {

	endpoint := fmt.Sprintf(
		"https://graph.facebook.com/%s/debug_token",
		s.Config.MetaGraphAPIVersion,
	)

	params := url.Values{}
	params.Set("input_token", accessToken)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint+"?"+params.Encode(),
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("failed to create token inspection request")
	}

	// debug_token is authorized with the app access token.
	req.Header.Set(
		"Authorization",
		"Bearer "+s.Config.MetaAppID+"|"+s.Config.MetaAppSecret,
	)

	resp, err := s.do(req)
	if err != nil {
		return "", fmt.Errorf("failed to inspect Meta token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", readMetaAPIError(resp)
	}

	var debug MetaDebugTokenResponse

	if err := json.NewDecoder(resp.Body).Decode(&debug); err != nil {
		return "", fmt.Errorf("failed to decode token inspection response: %w", err)
	}

	var wabaIDs []string
	var scopes []string

	for _, scope := range debug.Data.GranularScopes {
		scopes = append(scopes, scope.Scope)

		if scope.Scope == "whatsapp_business_management" {
			wabaIDs = scope.TargetIDs
		}
	}

	if len(wabaIDs) != 1 {
		return "", fmt.Errorf(
			"expected 1 shared WhatsApp Business Account, got %d (granted scopes: %s)",
			len(wabaIDs),
			strings.Join(scopes, ", "),
		)
	}

	return wabaIDs[0], nil
}

// findPhoneNumber returns the requested number from the WABA. If no ID
// is given, the WABA must have exactly one number.
func (s *MetaSignupService) findPhoneNumber(
	ctx context.Context,
	accessToken string,
	wabaID string,
	phoneNumberID string,
) (*MetaPhoneResponse, error) {

	endpoint := fmt.Sprintf(
		"https://graph.facebook.com/%s/%s/phone_numbers",
		s.Config.MetaGraphAPIVersion,
		url.PathEscape(wabaID),
	)

	params := url.Values{}
	params.Set("fields", "id,display_phone_number,verified_name")
	params.Set("limit", "100")

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint+"?"+params.Encode(),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create WABA phone number request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := s.do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve WABA phone numbers: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, readMetaAPIError(resp)
	}

	var phoneNumbers MetaPhoneNumbersResponse

	if err := json.NewDecoder(resp.Body).Decode(&phoneNumbers); err != nil {
		return nil, fmt.Errorf("failed to decode WABA phone numbers: %w", err)
	}

	if phoneNumberID == "" {
		if len(phoneNumbers.Data) != 1 {
			return nil, fmt.Errorf(
				"expected 1 phone number on WABA ID %s, got %d",
				wabaID,
				len(phoneNumbers.Data),
			)
		}

		return &phoneNumbers.Data[0], nil
	}

	for _, phone := range phoneNumbers.Data {
		if phone.ID == phoneNumberID {
			return &phone, nil
		}
	}

	return nil, fmt.Errorf(
		"phone number ID %s does not belong to WABA ID %s",
		phoneNumberID,
		wabaID,
	)
}

func (s *MetaSignupService) subscribeAppToWABA(
	ctx context.Context,
	accessToken string,
	wabaID string,
) error {

	endpoint := fmt.Sprintf(
		"https://graph.facebook.com/%s/%s/subscribed_apps",
		s.Config.MetaGraphAPIVersion,
		url.PathEscape(wabaID),
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to create WABA subscription request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := s.do(req)
	if err != nil {
		return fmt.Errorf("failed to subscribe app to WABA: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return readMetaAPIError(resp)
	}

	var result struct {
		Success bool `json:"success"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode WABA subscription response: %w", err)
	}

	if !result.Success {
		return fmt.Errorf("Meta did not confirm WABA subscription")
	}

	return nil
}

func readMetaAPIError(resp *http.Response) error {
	var apiError MetaAPIError

	if err := json.NewDecoder(resp.Body).Decode(&apiError); err == nil {
		if apiError.Error.Message != "" {
			return fmt.Errorf(
				"Meta API error (HTTP %d, code %s): %s",
				resp.StatusCode,
				strconv.Itoa(apiError.Error.Code),
				apiError.Error.Message,
			)
		}
	}

	return fmt.Errorf("Meta API returned HTTP status %d", resp.StatusCode)
}
