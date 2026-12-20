package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"whatsapp-notification-api/config"
	"whatsapp-notification-api/models"
	"whatsapp-notification-api/repositories"
	"whatsapp-notification-api/utils"
)

type MetaTemplateService struct {
	Config       *config.Config
	AccountRepo  *repositories.WhatsAppAccountRepository
	TemplateRepo *repositories.WhatsAppTemplateRepository
	HTTPClient   *http.Client
}

type CreateMetaTemplateRequest struct {
	Name       string          `json:"name"`
	Language   string          `json:"language"`
	Category   string          `json:"category"`
	Components json.RawMessage `json:"components"`
}

type metaTemplateResponse struct {
	ID             string `json:"id"`
	Status         string `json:"status"`
	Category       string `json:"category"`
	RejectedReason string `json:"rejected_reason"`
}

type metaTemplateListResponse struct {
	Data []struct {
		ID             string          `json:"id"`
		Name           string          `json:"name"`
		Language       string          `json:"language"`
		Category       string          `json:"category"`
		Status         string          `json:"status"`
		Components     json.RawMessage `json:"components"`
		RejectedReason string          `json:"rejected_reason"`
	} `json:"data"`
}

type metaAPIErrorResponse struct {
	Error struct {
		Message        string `json:"message"`
		Type           string `json:"type"`
		Code           int    `json:"code"`
		ErrorSubcode   int    `json:"error_subcode"`
		ErrorUserTitle string `json:"error_user_title"`
		ErrorUserMsg   string `json:"error_user_msg"`
		FBTraceID      string `json:"fbtrace_id"`
		ErrorData      struct {
			Details string `json:"details"`
		} `json:"error_data"`
	} `json:"error"`
}

func NewMetaTemplateService(
	cfg *config.Config,
	accountRepo *repositories.WhatsAppAccountRepository,
	templateRepo *repositories.WhatsAppTemplateRepository,
) *MetaTemplateService {
	return &MetaTemplateService{
		Config:       cfg,
		AccountRepo:  accountRepo,
		TemplateRepo: templateRepo,
		HTTPClient:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *MetaTemplateService) getAccountAndToken(
	ctx context.Context,
	merchantID int64,
	accountID int64,
) (*models.WhatsAppAccount, string, error) {

	account, err := s.AccountRepo.GetWhatsAppAccountByID(ctx, accountID)
	if err != nil {
		return nil, "", fmt.Errorf("could not retrieve WhatsApp account: %w", err)
	}

	if account.MerchantID != merchantID {
		return nil, "", fmt.Errorf("WhatsApp account does not belong to this merchant")
	}

	if !strings.EqualFold(account.ConnectionStatus, "connected") {
		return nil, "", fmt.Errorf("WhatsApp account is not connected")
	}

	if account.WABAID == "" {
		return nil, "", fmt.Errorf("WhatsApp account has no WABA ID")
	}

	if account.AccessTokenEncrypted == "" {
		return nil, "", fmt.Errorf("WhatsApp account has no stored access token")
	}

	accessToken, err := utils.DecryptToken(account.AccessTokenEncrypted)
	if err != nil {
		return nil, "", fmt.Errorf("could not decrypt WhatsApp access token: %w", err)
	}

	return account, accessToken, nil
}

func (s *MetaTemplateService) metaRequest(
	ctx context.Context,
	method string,
	endpoint string,
	accessToken string,
	body []byte,
) ([]byte, error) {

	url := fmt.Sprintf(
		"https://graph.facebook.com/%s/%s",
		s.Config.MetaGraphAPIVersion,
		endpoint,
	)

	var requestBody io.Reader
	if body != nil {
		requestBody = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, requestBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	client := s.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Meta API request failed: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("could not read Meta API response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiError metaAPIErrorResponse

		if json.Unmarshal(responseBody, &apiError) == nil &&
			apiError.Error.Message != "" {

			// Include Meta's diagnostic fields so the caller can identify
			// which template parameter Meta rejected. Never include the
			// request headers or access token in this error.
			return nil, fmt.Errorf(
				"Meta API returned HTTP %d: message=%q, type=%q, code=%d, error_subcode=%d, details=%q, user_title=%q, user_message=%q, fbtrace_id=%q",
				resp.StatusCode,
				apiError.Error.Message,
				apiError.Error.Type,
				apiError.Error.Code,
				apiError.Error.ErrorSubcode,
				apiError.Error.ErrorData.Details,
				apiError.Error.ErrorUserTitle,
				apiError.Error.ErrorUserMsg,
				apiError.Error.FBTraceID,
			)
		}

		// Preserve an unrecognized Meta error body for diagnosis.
		return nil, fmt.Errorf(
			"Meta API returned HTTP %d with an unrecognized error response: %s",
			resp.StatusCode,
			strings.TrimSpace(string(responseBody)),
		)
	}

	return responseBody, nil
}

func (s *MetaTemplateService) CreateTemplate(
	ctx context.Context,
	merchantID int64,
	accountID int64,
	input CreateMetaTemplateRequest,
) (*models.WhatsAppMessageTemplate, error) {

	if strings.TrimSpace(input.Name) == "" ||
		strings.TrimSpace(input.Language) == "" ||
		strings.TrimSpace(input.Category) == "" ||
		len(input.Components) == 0 {
		return nil, fmt.Errorf("name, language, category and components are required")
	}

	if !json.Valid(input.Components) {
		return nil, fmt.Errorf("components must contain valid JSON")
	}

	var components []json.RawMessage
	if err := json.Unmarshal(input.Components, &components); err != nil {
		return nil, fmt.Errorf("components must be a JSON array")
	}

	if len(components) == 0 {
		return nil, fmt.Errorf("at least one template component is required")
	}

	account, accessToken, err := s.getAccountAndToken(ctx, merchantID, accountID)
	if err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"name":       strings.TrimSpace(input.Name),
		"language":   strings.TrimSpace(input.Language),
		"category":   strings.ToUpper(strings.TrimSpace(input.Category)),
		"components": components,
	}

	requestBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("could not prepare template request: %w", err)
	}

	endpoint := account.WABAID + "/message_templates"

	responseBody, err := s.metaRequest(
		ctx,
		http.MethodPost,
		endpoint,
		accessToken,
		requestBody,
	)
	if err != nil {
		return nil, err
	}

	var metaResponse metaTemplateResponse
	if err := json.Unmarshal(responseBody, &metaResponse); err != nil {
		return nil, fmt.Errorf("could not parse Meta template response: %w", err)
	}

	if metaResponse.ID == "" {
		return nil, fmt.Errorf("Meta did not return a template ID")
	}

	now := time.Now()

	status := metaResponse.Status
	if status == "" {
		status = "PENDING"
	}

	template := &models.WhatsAppMessageTemplate{
		WhatsAppAccountID: account.ID,
		MetaTemplateID:    &metaResponse.ID,
		Name:              strings.TrimSpace(input.Name),
		Language:          strings.TrimSpace(input.Language),
		Category:          strings.ToUpper(strings.TrimSpace(input.Category)),
		Components:        input.Components,
		Status:            status,
		SubmittedAt:       &now,
		StatusUpdatedAt:   &now,
	}

	if metaResponse.RejectedReason != "" {
		template.RejectionReason = &metaResponse.RejectedReason
	}

	id, err := s.TemplateRepo.Create(ctx, template)
	if err != nil {
		return nil, fmt.Errorf(
			"template was submitted to Meta but could not be saved locally: %w",
			err,
		)
	}

	template.ID = id

	savedTemplate, err := s.TemplateRepo.GetByID(ctx, merchantID, id)
	if err != nil {
		return nil, fmt.Errorf(
			"template was saved but could not be retrieved: %w",
			err,
		)
	}

	return savedTemplate, nil
}

func (s *MetaTemplateService) SyncTemplates(
	ctx context.Context,
	merchantID int64,
	accountID int64,
) (int, error) {

	account, accessToken, err := s.getAccountAndToken(ctx, merchantID, accountID)
	if err != nil {
		return 0, err
	}

	endpoint := account.WABAID +
		"/message_templates?fields=id,name,status,category,language,components,rejected_reason&limit=1000"

	responseBody, err := s.metaRequest(
		ctx,
		http.MethodGet,
		endpoint,
		accessToken,
		nil,
	)
	if err != nil {
		return 0, err
	}

	var metaResponse metaTemplateListResponse
	if err := json.Unmarshal(responseBody, &metaResponse); err != nil {
		return 0, fmt.Errorf("could not parse Meta templates response: %w", err)
	}

	syncedCount := 0

	for _, item := range metaResponse.Data {
		if item.ID == "" || item.Name == "" || item.Language == "" {
			continue
		}

		metaTemplateID := item.ID

		template := &models.WhatsAppMessageTemplate{
			WhatsAppAccountID: account.ID,
			MetaTemplateID:    &metaTemplateID,
			Name:              item.Name,
			Language:          item.Language,
			Category:          item.Category,
			Components:        item.Components,
			Status:            item.Status,
			LastSyncedAt:      timePointer(time.Now()),
		}

		if item.RejectedReason != "" {
			template.RejectionReason = &item.RejectedReason
		}

		if err := s.TemplateRepo.SaveSyncedTemplate(ctx, template); err != nil {
			return syncedCount, fmt.Errorf(
				"could not save synchronized template %s: %w",
				item.Name,
				err,
			)
		}

		syncedCount++
	}

	return syncedCount, nil
}

func (s *MetaTemplateService) ListTemplates(
	ctx context.Context,
	merchantID int64,
	accountID int64,
) ([]models.WhatsAppMessageTemplate, error) {

	_, _, err := s.getAccountAndToken(ctx, merchantID, accountID)
	if err != nil {
		return nil, err
	}

	return s.TemplateRepo.GetByAccountID(ctx, merchantID, accountID)
}

func (s *MetaTemplateService) ListApprovedTemplates(
	ctx context.Context,
	merchantID int64,
	accountID int64,
) ([]models.WhatsAppMessageTemplate, error) {

	_, _, err := s.getAccountAndToken(ctx, merchantID, accountID)
	if err != nil {
		return nil, err
	}

	return s.TemplateRepo.GetApprovedByAccountID(ctx, merchantID, accountID)
}

func timePointer(value time.Time) *time.Time {
	return &value
}
