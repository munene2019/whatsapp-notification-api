// handlers/whatsapp_handler.go
package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"whatsapp-notification-api/config"
	"whatsapp-notification-api/middleware"
	"whatsapp-notification-api/models"
	"whatsapp-notification-api/repositories"
	"whatsapp-notification-api/services"
)

type WhatsAppHandler struct {
	Service            *services.WhatsAppService
	Repository         *repositories.ScheduledRepository
	IncomingRepository *repositories.IncomingMessageRepository
	WalletRepository   *repositories.WalletRepository
	PricingRepository  *repositories.PricingRepository
	TemplateRepository *repositories.WhatsAppTemplateRepository
	Config             *config.Config
}

func NewWhatsAppHandler(
	service *services.WhatsAppService,
	repository *repositories.ScheduledRepository,
	cfg *config.Config,
) *WhatsAppHandler {
	handler := &WhatsAppHandler{
		Service:    service,
		Repository: repository,
		Config:     cfg,
	}

	if repository != nil && repository.DB != nil {
		db := repository.DB

		handler.IncomingRepository = repositories.NewIncomingMessageRepository(db)
		handler.WalletRepository = repositories.NewWalletRepository(db)
		handler.PricingRepository = repositories.NewPricingRepository(db)
		handler.TemplateRepository = repositories.NewWhatsAppTemplateRepository(db)
	}

	return handler
}

// Get the authenticated merchant ID from the API-key middleware.
func getMerchantID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	merchantID, ok := middleware.GetAuthenticatedMerchantID(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]interface{}{
			"success": false,
			"error":   "Merchant authentication required",
		})
		return 0, false
	}

	return merchantID, true
}

// Send handles a single WhatsApp message with prepaid wallet billing.
func (h *WhatsAppHandler) Send(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"success": false,
			"error":   "Method not allowed",
		})
		return
	}

	merchantID, ok := getMerchantID(w, r)
	if !ok {
		return
	}

	if h.Service == nil || h.Repository == nil ||
		h.PricingRepository == nil || h.TemplateRepository == nil ||
		h.WalletRepository == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Message sending or billing services are not configured",
		})
		return
	}

	var request models.SendRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Invalid JSON request: " + err.Error(),
		})
		return
	}

	if request.WhatsAppAccountID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "A valid whatsapp_account_id is required",
		})
		return
	}

	request.To = strings.TrimSpace(request.To)
	request.Template.Name = strings.TrimSpace(request.Template.Name)
	request.Template.Language.Code = strings.TrimSpace(request.Template.Language.Code)

	if request.Template.Name == "" || request.Template.Language.Code == "" {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Template name and language are required",
		})
		return
	}

	if err := h.Service.ValidateAccountForMerchant(
		r.Context(),
		request.WhatsAppAccountID,
		merchantID,
	); err != nil {
		writeJSON(w, http.StatusForbidden, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	category, err := h.TemplateRepository.GetApprovedTemplateCategory(
		r.Context(),
		merchantID,
		request.WhatsAppAccountID,
		request.Template.Name,
		request.Template.Language.Code,
	)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	price, err := h.PricingRepository.GetMessagePrice(
		r.Context(),
		merchantID,
		category,
	)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]interface{}{
			"success": false,
			"error":   "Unable to retrieve message pricing: " + err.Error(),
		})
		return
	}

	if price == nil || !price.Amount.IsPositive() || price.Currency != "KES" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]interface{}{
			"success": false,
			"error":   "A valid KES message price is not configured",
		})
		return
	}

	payload, err := json.Marshal(request)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Failed to encode WhatsApp payload",
		})
		return
	}

	historyID, err := h.Repository.CreateImmediateHistory(
		r.Context(),
		request.WhatsAppAccountID,
		request.To,
		request.Template.Name,
		request.Template.Language.Code,
		payload,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Failed to save message history: " + err.Error(),
		})
		return
	}

	reservationReference := fmt.Sprintf("message-reservation-%d", historyID)
	releaseReference := fmt.Sprintf("message-release-%d", historyID)

	err = h.WalletRepository.ReserveFunds(
		r.Context(),
		merchantID,
		price.Amount.StringFixed(6),
		reservationReference,
		fmt.Sprintf("Reservation for WhatsApp message history %d", historyID),
		&historyID,
	)
	if err != nil {
		updateErr := h.Repository.UpdateImmediateHistory(
			r.Context(),
			historyID,
			"failed",
			"",
			"Wallet reservation failed: "+err.Error(),
		)
		if updateErr != nil {
			log.Printf("Failed to update history ID %d: %v", historyID, updateErr)
		}

		writeJSON(w, http.StatusPaymentRequired, map[string]interface{}{
			"success":    false,
			"error":      "Unable to reserve wallet funds: " + err.Error(),
			"history_id": historyID,
		})
		return
	}

	result, err := h.Service.SendMessageForMerchant(
		r.Context(),
		merchantID,
		request,
	)

	if err != nil {
		releaseErr := h.WalletRepository.ReleaseFunds(
			r.Context(),
			merchantID,
			reservationReference,
			releaseReference,
			fmt.Sprintf("Released after Meta rejected message history %d", historyID),
		)

		if releaseErr != nil {
			log.Printf(
				"CRITICAL: Failed to release reservation for history ID %d: %v",
				historyID,
				releaseErr,
			)
		}

		updateErr := h.Repository.UpdateImmediateHistory(
			r.Context(),
			historyID,
			"failed",
			"",
			err.Error(),
		)
		if updateErr != nil {
			log.Printf("Failed to update history ID %d: %v", historyID, updateErr)
		}

		response := map[string]interface{}{
			"success":    false,
			"error":      err.Error(),
			"history_id": historyID,
		}

		if releaseErr != nil {
			response["billing_warning"] = "Message failed, but the wallet reservation could not be released automatically. Reconciliation is required."
		}

		writeJSON(w, http.StatusBadGateway, response)
		return
	}

	providerMessageID := getProviderMessageID(result)

	updateErr := h.Repository.UpdateImmediateHistory(
		r.Context(),
		historyID,
		"accepted",
		providerMessageID,
		"",
	)

	response := map[string]interface{}{
		"success":    true,
		"message":    "WhatsApp message submitted successfully",
		"history_id": historyID,
		"billing": map[string]interface{}{
			"status":   "reserved",
			"amount":   price.Amount.StringFixed(6),
			"currency": price.Currency,
			"category": price.Category,
			"source":   price.Source,
		},
		"data": result,
	}

	if providerMessageID == "" {
		response["billing_warning"] = "Message was submitted, but Meta returned no provider message ID. Automatic webhook settlement may not be possible."
	}

	if updateErr != nil {
		log.Printf("Failed to update history ID %d: %v", historyID, updateErr)
		response["history_warning"] = "Message submitted, but history status update failed"
	}

	writeJSON(w, http.StatusOK, response)
}

// Bulk handles sending WhatsApp messages to multiple recipients
// with individual prepaid wallet reservations.
func (h *WhatsAppHandler) Bulk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"success": false,
			"error":   "Method not allowed",
		})
		return
	}

	merchantID, ok := getMerchantID(w, r)
	if !ok {
		return
	}

	if h.Service == nil || h.Repository == nil ||
		h.WalletRepository == nil || h.PricingRepository == nil ||
		h.TemplateRepository == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Bulk messaging dependencies are not configured",
		})
		return
	}

	var request models.BulkRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Invalid JSON request: " + err.Error(),
		})
		return
	}

	if request.WhatsAppAccountID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "A valid whatsapp_account_id is required",
		})
		return
	}

	if len(request.Recipients) == 0 || len(request.Recipients) > 500 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Provide between 1 and 500 recipients",
		})
		return
	}

	templateName := strings.TrimSpace(request.TemplateName)
	language := strings.TrimSpace(request.Language)

	if templateName == "" || language == "" {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Template name and language are required",
		})
		return
	}

	if err := h.Service.ValidateAccountForMerchant(
		r.Context(),
		request.WhatsAppAccountID,
		merchantID,
	); err != nil {
		writeJSON(w, http.StatusForbidden, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	category, err := h.TemplateRepository.GetApprovedTemplateCategory(
		r.Context(),
		merchantID,
		request.WhatsAppAccountID,
		templateName,
		language,
	)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	price, err := h.PricingRepository.GetMessagePrice(
		r.Context(),
		merchantID,
		category,
	)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]interface{}{
			"success": false,
			"error":   "Unable to retrieve message pricing: " + err.Error(),
		})
		return
	}

	if price == nil || !price.Amount.IsPositive() || price.Currency != "KES" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]interface{}{
			"success": false,
			"error":   "A valid KES message price is not configured",
		})
		return
	}

	results := make([]map[string]interface{}, 0, len(request.Recipients))
	successCount := 0
	failureCount := 0

	phonePattern := regexp.MustCompile(`^[1-9][0-9]{7,14}$`)

	for _, recipient := range request.Recipients {
		recipient = strings.TrimSpace(recipient)

		templateParameters := make([]models.Parameter, 0, len(request.Parameters))
		for _, parameter := range request.Parameters {
			templateParameters = append(templateParameters, models.Parameter{
				Type: "text",
				Text: parameter,
			})
		}

		var templateComponents []models.Component
		if len(templateParameters) > 0 {
			templateComponents = []models.Component{
				{
					Type:       "body",
					Parameters: templateParameters,
				},
			}
		}

		sendRequest := models.SendRequest{
			WhatsAppAccountID: request.WhatsAppAccountID,
			MessagingProduct:  "whatsapp",
			To:                recipient,
			Type:              "template",
			Template: models.Template{
				Name:       templateName,
				Language:   models.Language{Code: language},
				Components: templateComponents,
			},
		}

		payload, err := json.Marshal(sendRequest)
		if err != nil {
			failureCount++
			results = append(results, map[string]interface{}{
				"to":      recipient,
				"success": false,
				"error":   "Failed to encode message payload",
			})
			continue
		}

		historyID, err := h.Repository.CreateImmediateHistory(
			r.Context(),
			request.WhatsAppAccountID,
			recipient,
			templateName,
			language,
			payload,
		)
		if err != nil {
			failureCount++
			log.Printf("Failed to save history for %s: %v", recipient, err)

			results = append(results, map[string]interface{}{
				"to":      recipient,
				"success": false,
				"error":   "Failed to save message history: " + err.Error(),
			})
			continue
		}

		if !phonePattern.MatchString(recipient) {
			failureCount++

			errMessage := "Invalid phone number. Use international format without +"

			updateErr := h.Repository.UpdateImmediateHistory(
				r.Context(),
				historyID,
				"failed",
				"",
				errMessage,
			)

			item := map[string]interface{}{
				"to":         recipient,
				"success":    false,
				"history_id": historyID,
				"error":      errMessage,
			}

			if updateErr != nil {
				log.Printf("Failed to update history ID %d: %v", historyID, updateErr)
				item["history_warning"] = "Failed to update message history"
			}

			results = append(results, item)
			continue
		}

		reservationReference := fmt.Sprintf("message-reservation-%d", historyID)
		releaseReference := fmt.Sprintf("message-release-%d", historyID)

		err = h.WalletRepository.ReserveFunds(
			r.Context(),
			merchantID,
			price.Amount.StringFixed(6),
			reservationReference,
			fmt.Sprintf("Bulk message reservation for history %d", historyID),
			&historyID,
		)
		if err != nil {
			failureCount++

			errMessage := "Wallet reservation failed: " + err.Error()

			updateErr := h.Repository.UpdateImmediateHistory(
				r.Context(),
				historyID,
				"failed",
				"",
				errMessage,
			)

			item := map[string]interface{}{
				"to":         recipient,
				"success":    false,
				"history_id": historyID,
				"error":      errMessage,
			}

			if updateErr != nil {
				log.Printf("Failed to update history ID %d: %v", historyID, updateErr)
				item["history_warning"] = "Failed to update message history"
			}

			results = append(results, item)
			continue
		}

		result, err := h.Service.SendMessageForMerchant(
			r.Context(),
			merchantID,
			sendRequest,
		)

		if err != nil {
			failureCount++

			releaseErr := h.WalletRepository.ReleaseFunds(
				r.Context(),
				merchantID,
				reservationReference,
				releaseReference,
				fmt.Sprintf("Released after Meta rejected bulk message history %d", historyID),
			)

			updateErr := h.Repository.UpdateImmediateHistory(
				r.Context(),
				historyID,
				"failed",
				"",
				err.Error(),
			)

			item := map[string]interface{}{
				"to":         recipient,
				"success":    false,
				"history_id": historyID,
				"error":      err.Error(),
			}

			if releaseErr != nil {
				log.Printf(
					"CRITICAL: Failed to release bulk reservation for history ID %d: %v",
					historyID,
					releaseErr,
				)
				item["billing_warning"] = "Message failed, but wallet reservation could not be released automatically. Reconciliation is required."
			}

			if updateErr != nil {
				log.Printf("Failed to update history ID %d: %v", historyID, updateErr)
				item["history_warning"] = "Failed to update message history"
			}

			results = append(results, item)
			continue
		}

		providerMessageID := getProviderMessageID(result)

		updateErr := h.Repository.UpdateImmediateHistory(
			r.Context(),
			historyID,
			"accepted",
			providerMessageID,
			"",
		)

		successCount++

		item := map[string]interface{}{
			"to":         recipient,
			"success":    true,
			"history_id": historyID,
			"billing": map[string]interface{}{
				"status":   "reserved",
				"amount":   price.Amount.StringFixed(6),
				"currency": price.Currency,
				"category": price.Category,
				"source":   price.Source,
			},
			"data": result,
		}

		if providerMessageID == "" {
			item["billing_warning"] = "Message was submitted, but Meta returned no provider message ID. Automatic webhook settlement may not be possible."
		}

		if updateErr != nil {
			log.Printf("Failed to update history ID %d: %v", historyID, updateErr)
			item["history_warning"] = "Message submitted, but history status update failed"
		}

		results = append(results, item)
	}

	statusCode := http.StatusOK
	if failureCount > 0 {
		statusCode = http.StatusMultiStatus
	}

	writeJSON(w, statusCode, map[string]interface{}{
		"success":    failureCount == 0,
		"total":      len(request.Recipients),
		"successful": successCount,
		"failed":     failureCount,
		"results":    results,
	})
}

// getSchedulePrice retrieves the approved template category and applicable KES price.
func (h *WhatsAppHandler) getSchedulePrice(
	r *http.Request,
	merchantID int64,
	accountID int64,
	templateName string,
	language string,
) (string, error) {
	if h == nil ||
		h.Repository == nil ||
		h.PricingRepository == nil ||
		h.TemplateRepository == nil ||
		h.WalletRepository == nil {
		return "", fmt.Errorf("scheduled messaging billing services are not configured")
	}

	category, err := h.TemplateRepository.GetApprovedTemplateCategory(
		r.Context(),
		merchantID,
		accountID,
		templateName,
		language,
	)
	if err != nil {
		return "", fmt.Errorf("unable to verify approved template: %w", err)
	}

	price, err := h.PricingRepository.GetMessagePrice(
		r.Context(),
		merchantID,
		category,
	)
	if err != nil {
		return "", fmt.Errorf("unable to retrieve message pricing: %w", err)
	}

	if price == nil || !price.Amount.IsPositive() || price.Currency != "KES" {
		return "", fmt.Errorf("a valid KES message price is not configured")
	}

	return price.Amount.StringFixed(6), nil
}

// Schedule handles scheduling one WhatsApp message.
// The applicable wallet amount is reserved when the schedule is created.
func (h *WhatsAppHandler) Schedule(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"success": false,
			"error":   "Method not allowed",
		})
		return
	}

	merchantID, ok := getMerchantID(w, r)
	if !ok {
		return
	}

	if h == nil || h.Service == nil || h.Repository == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Scheduled messaging services are not configured",
		})
		return
	}

	var request models.ScheduleRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Invalid JSON request: " + err.Error(),
		})
		return
	}

	if request.WhatsAppAccountID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "A valid whatsapp_account_id is required",
		})
		return
	}

	request.To = strings.TrimSpace(request.To)
	request.Template.Name = strings.TrimSpace(request.Template.Name)
	request.Template.Language.Code = strings.TrimSpace(request.Template.Language.Code)

	if err := validateSchedule(
		request.To,
		request.Template,
		request.ScheduledAt,
	); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	if err := h.Service.ValidateAccountForMerchant(
		r.Context(),
		request.WhatsAppAccountID,
		merchantID,
	); err != nil {
		writeJSON(w, http.StatusForbidden, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	amount, err := h.getSchedulePrice(
		r,
		merchantID,
		request.WhatsAppAccountID,
		request.Template.Name,
		request.Template.Language.Code,
	)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	sendRequest := request.SendRequest
	sendRequest.WhatsAppAccountID = request.WhatsAppAccountID
	sendRequest.To = request.To
	sendRequest.Template = request.Template

	if sendRequest.MessagingProduct == "" {
		sendRequest.MessagingProduct = "whatsapp"
	}

	if sendRequest.Type == "" {
		sendRequest.Type = "template"
	}

	payload, err := json.Marshal(sendRequest)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Failed to encode WhatsApp payload",
		})
		return
	}

	accountID := request.WhatsAppAccountID

	message := models.ScheduledMessage{
		WhatsAppAccountID: &accountID,
		Recipient:         sendRequest.To,
		TemplateName:      request.Template.Name,
		LanguageCode:      request.Template.Language.Code,
		Payload:           payload,
		ScheduledAt:       request.ScheduledAt.UTC(),
	}

	saved, err := h.Repository.CreateBillableForMerchant(
		r.Context(),
		merchantID,
		message,
		amount,
	)
	if err != nil {
		statusCode := http.StatusForbidden
		if strings.Contains(strings.ToLower(err.Error()), "insufficient") {
			statusCode = http.StatusPaymentRequired
		}

		writeJSON(w, statusCode, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "WhatsApp message scheduled successfully. Wallet funds have been reserved.",
		"billing": map[string]interface{}{
			"status":   "reserved",
			"amount":   amount,
			"currency": "KES",
		},
		"data": saved,
	})
}

// ScheduleBulk handles scheduling messages for multiple recipients.
// All schedules and wallet reservations are committed atomically.
func (h *WhatsAppHandler) ScheduleBulk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"success": false,
			"error":   "Method not allowed",
		})
		return
	}

	merchantID, ok := getMerchantID(w, r)
	if !ok {
		return
	}

	if h == nil || h.Service == nil || h.Repository == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Scheduled messaging services are not configured",
		})
		return
	}

	var request models.BulkScheduleRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Invalid JSON request: " + err.Error(),
		})
		return
	}

	if request.WhatsAppAccountID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "A valid whatsapp_account_id is required",
		})
		return
	}

	if len(request.Recipients) == 0 || len(request.Recipients) > 500 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Provide between 1 and 500 recipients",
		})
		return
	}

	request.Template.Name = strings.TrimSpace(request.Template.Name)
	request.Template.Language.Code = strings.TrimSpace(request.Template.Language.Code)

	if request.Template.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Template name is required",
		})
		return
	}

	if request.Template.Language.Code == "" {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Template language is required",
		})
		return
	}

	now := time.Now()

	if request.ScheduledAt.IsZero() || !request.ScheduledAt.After(now) {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "scheduled_at must be a future date and time",
		})
		return
	}

	if err := h.Service.ValidateAccountForMerchant(
		r.Context(),
		request.WhatsAppAccountID,
		merchantID,
	); err != nil {
		writeJSON(w, http.StatusForbidden, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	log.Printf(
		"SCHEDULE DEBUG: received=%s, utc=%s, server_now=%s, seconds_until=%.2f",
		request.ScheduledAt.Format(time.RFC3339Nano),
		request.ScheduledAt.UTC().Format(time.RFC3339Nano),
		now.Format(time.RFC3339Nano),
		request.ScheduledAt.Sub(now).Seconds(),
	)

	phonePattern := regexp.MustCompile(`^[1-9][0-9]{7,14}$`)
	seen := make(map[string]bool)

	for i, recipient := range request.Recipients {
		recipient = strings.TrimSpace(recipient)
		request.Recipients[i] = recipient

		if !phonePattern.MatchString(recipient) {
			writeJSON(w, http.StatusBadRequest, map[string]interface{}{
				"success": false,
				"error":   "Invalid recipient phone number: " + recipient,
			})
			return
		}

		if seen[recipient] {
			writeJSON(w, http.StatusBadRequest, map[string]interface{}{
				"success": false,
				"error":   "Duplicate recipient: " + recipient,
			})
			return
		}

		seen[recipient] = true
	}

	amount, err := h.getSchedulePrice(
		r,
		merchantID,
		request.WhatsAppAccountID,
		request.Template.Name,
		request.Template.Language.Code,
	)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	messages := make([]models.ScheduledMessage, 0, len(request.Recipients))
	accountID := request.WhatsAppAccountID

	for _, recipient := range request.Recipients {
		sendRequest := models.SendRequest{
			WhatsAppAccountID: request.WhatsAppAccountID,
			MessagingProduct:  "whatsapp",
			To:                recipient,
			Type:              "template",
			Template:          request.Template,
		}

		payload, err := json.Marshal(sendRequest)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"success": false,
				"error":   "Failed to encode WhatsApp payload",
			})
			return
		}

		messages = append(messages, models.ScheduledMessage{
			WhatsAppAccountID: &accountID,
			Recipient:         recipient,
			TemplateName:      request.Template.Name,
			LanguageCode:      request.Template.Language.Code,
			Payload:           payload,
			ScheduledAt:       request.ScheduledAt.UTC(),
		})
	}

	saved, err := h.Repository.CreateBulkBillableForMerchant(
		r.Context(),
		merchantID,
		messages,
		amount,
	)
	if err != nil {
		statusCode := http.StatusForbidden
		if strings.Contains(strings.ToLower(err.Error()), "insufficient") {
			statusCode = http.StatusPaymentRequired
		}

		writeJSON(w, statusCode, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	for _, message := range saved {
		log.Printf(
			"SCHEDULE SAVED: id=%d, recipient=%s, scheduled_at=%s, status=%s",
			message.ID,
			message.Recipient,
			message.ScheduledAt.Format(time.RFC3339Nano),
			message.Status,
		)
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "Bulk WhatsApp messages scheduled successfully. Wallet funds have been reserved.",
		"total":   len(saved),
		"billing": map[string]interface{}{
			"status":         "reserved",
			"amount_each":    amount,
			"currency":       "KES",
			"total_messages": len(saved),
		},
		"data": saved,
	})
}

// GetScheduled retrieves only the authenticated merchant's scheduled messages.
func (h *WhatsAppHandler) GetScheduled(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"success": false,
			"error":   "Method not allowed",
		})
		return
	}

	merchantID, ok := getMerchantID(w, r)
	if !ok {
		return
	}

	messages, err := h.Repository.GetAllByMerchantID(
		r.Context(),
		merchantID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"total":   len(messages),
		"data":    messages,
	})
}

// CancelScheduled cancels only the authenticated merchant's pending message.
func (h *WhatsAppHandler) CancelScheduled(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"success": false,
			"error":   "Method not allowed",
		})
		return
	}

	merchantID, ok := getMerchantID(w, r)
	if !ok {
		return
	}

	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/whatsapp/scheduled/",
	)

	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Invalid scheduled message ID",
		})
		return
	}

	if err := h.Repository.CancelByMerchantID(
		r.Context(),
		id,
		merchantID,
	); err != nil {
		writeJSON(w, http.StatusConflict, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Scheduled message cancelled successfully",
		"id":      id,
	})
}

// Webhook handles Meta webhook verification and notifications.
// This endpoint must remain publicly accessible to Meta.
func (h *WhatsAppHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	log.Println("========== WEBHOOK ROUTE HIT ==========")
	log.Printf("Method: %s", r.Method)
	log.Printf("Path: %s", r.URL.Path)
	log.Printf("Remote Address: %s", r.RemoteAddr)

	switch r.Method {
	case http.MethodGet:
		log.Println("Processing GET webhook verification")
		h.verifyWebhook(w, r)

	case http.MethodPost:
		log.Println("Processing POST webhook notification")
		h.receiveWebhook(w, r)

	default:
		log.Printf("Unsupported webhook method: %s", r.Method)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"success": false,
			"error":   "Method not allowed",
		})
	}
}

func (h *WhatsAppHandler) verifyWebhook(w http.ResponseWriter, r *http.Request) {
	log.Println("========== WEBHOOK VERIFICATION ==========")

	if h.Config == nil || h.Config.WebhookVerifyToken == "" {
		log.Println("ERROR: Webhook verification token is not configured")
		http.Error(w, "Webhook verification is not configured", http.StatusInternalServerError)
		return
	}

	mode := r.URL.Query().Get("hub.mode")
	token := r.URL.Query().Get("hub.verify_token")
	challenge := r.URL.Query().Get("hub.challenge")

	log.Printf("Verification mode: %s", mode)
	log.Printf("Challenge received: %t", challenge != "")

	if mode != "subscribe" ||
		!hmac.Equal([]byte(token), []byte(h.Config.WebhookVerifyToken)) ||
		challenge == "" {
		log.Println("ERROR: Webhook verification failed")
		http.Error(w, "Webhook verification failed", http.StatusForbidden)
		return
	}

	log.Println("Webhook verification successful")

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write([]byte(challenge)); err != nil {
		log.Printf("Failed to write webhook challenge: %v", err)
	}
}

func (h *WhatsAppHandler) receiveWebhook(w http.ResponseWriter, r *http.Request) {
	log.Println("========== WHATSAPP WEBHOOK RECEIVED ==========")
	log.Printf("Method: %s", r.Method)
	log.Printf("Remote Address: %s", r.RemoteAddr)

	if h.Config == nil || h.Config.WhatsAppAppSecret == "" {
		log.Println("ERROR: Webhook App Secret is not configured")
		http.Error(w, "Webhook App Secret is not configured", http.StatusInternalServerError)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 2*1024*1024))
	if err != nil {
		log.Printf("ERROR: Failed to read webhook request: %v", err)
		http.Error(w, "Failed to read webhook request", http.StatusBadRequest)
		return
	}

	log.Printf("Webhook request body received: %d bytes", len(body))

	signature := r.Header.Get("X-Hub-Signature-256")

	if !h.verifyWebhookSignature(body, signature) {
		log.Println("ERROR: Invalid webhook signature")
		http.Error(w, "Invalid webhook signature", http.StatusUnauthorized)
		return
	}

	log.Println("Webhook signature verified successfully")

	var payload models.WhatsAppWebhookPayload

	if err := json.Unmarshal(body, &payload); err != nil {
		log.Printf("ERROR: Invalid webhook JSON: %v", err)
		http.Error(w, "Invalid webhook JSON", http.StatusBadRequest)
		return
	}

	log.Printf("Webhook object: %s", payload.Object)

	statusCount := 0
	incomingCount := 0

	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			log.Printf("Webhook field: %s", change.Field)

			phoneNumberID := strings.TrimSpace(change.Value.Metadata.PhoneNumberID)

			for _, message := range change.Value.Messages {
				incomingCount++

				if h.IncomingRepository == nil {
					log.Println("ERROR: Incoming message repository is not configured")
					continue
				}

				if phoneNumberID == "" {
					log.Println("ERROR: Incoming message has no phone_number_id")
					continue
				}

				timestamp, err := strconv.ParseInt(message.Timestamp, 10, 64)
				if err != nil {
					log.Printf(
						"ERROR: Invalid incoming message timestamp for %s: %v",
						message.ID,
						err,
					)
					continue
				}

				receivedAt := time.Unix(timestamp, 0).UTC()

				content, mediaID, mediaMimeType := extractIncomingMessageContent(message)

				incoming := &repositories.IncomingMessage{
					PhoneNumberID:     phoneNumberID,
					SenderPhone:       message.From,
					ProviderMessageID: message.ID,
					MessageType:       message.Type,
					MessageContent:    content,
					MediaID:           mediaID,
					MediaMimeType:     mediaMimeType,
					ReceivedAt:        receivedAt,
				}

				if err := h.IncomingRepository.Save(r.Context(), incoming); err != nil {
					log.Printf(
						"INCOMING MESSAGE SAVE FAILED | Message ID: %s | Error: %v",
						message.ID,
						err,
					)
					continue
				}

				log.Printf(
					"INCOMING MESSAGE SAVED | Message ID: %s | Sender: %s | Type: %s | Phone Number ID: %s",
					message.ID,
					message.From,
					message.Type,
					phoneNumberID,
				)
			}

			for _, status := range change.Value.Statuses {
				statusCount++

				log.Println("----------------------------------------")
				log.Printf("MESSAGE ID: %s", status.ID)
				log.Printf("RECIPIENT: %s", status.RecipientID)
				log.Printf("STATUS RECEIVED: %s", status.Status)
				log.Printf("TIMESTAMP: %s", status.Timestamp)

				timestamp, err := strconv.ParseInt(status.Timestamp, 10, 64)
				if err != nil {
					log.Printf(
						"ERROR: Invalid timestamp for message %s: %v",
						status.ID,
						err,
					)
					continue
				}

				eventTime := time.Unix(timestamp, 0).UTC()
				errorMessage := webhookErrorMessage(status.Errors)

				if errorMessage != "" {
					log.Printf("WHATSAPP ERROR: %s", errorMessage)
				}

				if h.Repository == nil {
					log.Println("ERROR: Scheduled repository is not configured")
					http.Error(
						w,
						"Webhook repository is not configured",
						http.StatusInternalServerError,
					)
					return
				}

				err = h.Repository.ProcessWebhookStatus(
					r.Context(),
					status.ID,
					status.Status,
					eventTime,
					errorMessage,
					status.RecipientID,
					status.Pricing,
				)

				if err != nil {
					log.Printf(
						"WEBHOOK DATABASE TRANSACTION FAILED | Message ID: %s | Status: %s | Error: %v",
						status.ID,
						status.Status,
						err,
					)

					http.Error(
						w,
						"Failed to process webhook status",
						http.StatusInternalServerError,
					)
					return
				}

				log.Printf(
					"WEBHOOK STATUS PROCESSED | Message ID: %s | Recipient: %s | Status: %s",
					status.ID,
					status.RecipientID,
					status.Status,
				)

				if (status.Status == "delivered" || status.Status == "read") &&
					status.Pricing != nil &&
					status.Pricing.Billable != nil {

					log.Printf(
						"BILLING USAGE PROCESSED | Message ID: %s | Billable: %t | Category: %s",
						status.ID,
						*status.Pricing.Billable,
						status.Pricing.Category,
					)
				}
			}
		}
	}

	if incomingCount == 0 {
		log.Println("No incoming messages were included in this webhook")
	}

	if statusCount == 0 {
		log.Println("No outgoing message status events were included in this webhook")
	}

	log.Printf(
		"Webhook processing summary: incoming_messages=%d, status_events=%d",
		incomingCount,
		statusCount,
	)

	log.Println("========== WEBHOOK PROCESSING COMPLETED ==========")

	w.WriteHeader(http.StatusOK)
}

// extractIncomingMessageContent extracts text and media information
// from Meta's incoming WhatsApp webhook message.
func extractIncomingMessageContent(
	message models.WhatsAppWebhookMessage,
) (*string, *string, *string) {
	var content *string
	var mediaID *string
	var mediaMimeType *string

	switch strings.ToLower(message.Type) {
	case "text":
		if message.Text != nil {
			value := message.Text.Body
			content = &value
		}

	case "image":
		if message.Image != nil {
			mediaID = stringPointer(message.Image.ID)
			mediaMimeType = stringPointer(message.Image.MimeType)

			if message.Image.Caption != "" {
				value := message.Image.Caption
				content = &value
			}
		}

	case "audio":
		if message.Audio != nil {
			mediaID = stringPointer(message.Audio.ID)
			mediaMimeType = stringPointer(message.Audio.MimeType)
		}

	case "video":
		if message.Video != nil {
			mediaID = stringPointer(message.Video.ID)
			mediaMimeType = stringPointer(message.Video.MimeType)

			if message.Video.Caption != "" {
				value := message.Video.Caption
				content = &value
			}
		}

	case "document":
		if message.Document != nil {
			mediaID = stringPointer(message.Document.ID)
			mediaMimeType = stringPointer(message.Document.MimeType)

			if message.Document.Caption != "" {
				value := message.Document.Caption
				content = &value
			}
		}

	case "sticker":
		if message.Sticker != nil {
			mediaID = stringPointer(message.Sticker.ID)
			mediaMimeType = stringPointer(message.Sticker.MimeType)
		}
	}

	return content, mediaID, mediaMimeType
}

func stringPointer(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func (h *WhatsAppHandler) verifyWebhookSignature(body []byte, signature string) bool {
	if h.Config == nil || h.Config.WhatsAppAppSecret == "" {
		return false
	}

	if !strings.HasPrefix(signature, "sha256=") {
		return false
	}

	providedSignature, err := hex.DecodeString(strings.TrimPrefix(signature, "sha256="))
	if err != nil {
		return false
	}

	mac := hmac.New(sha256.New, []byte(h.Config.WhatsAppAppSecret))
	_, _ = mac.Write(body)

	expectedSignature := mac.Sum(nil)

	return hmac.Equal(providedSignature, expectedSignature)
}

func webhookErrorMessage(errors []struct {
	Code    int    `json:"code"`
	Title   string `json:"title"`
	Message string `json:"message"`
}) string {
	if len(errors) == 0 {
		return ""
	}

	messages := make([]string, 0, len(errors))

	for _, item := range errors {
		parts := make([]string, 0, 3)

		if item.Code != 0 {
			parts = append(parts, fmt.Sprintf("Code: %d", item.Code))
		}

		if item.Title != "" {
			parts = append(parts, item.Title)
		}

		if item.Message != "" {
			parts = append(parts, item.Message)
		}

		if len(parts) > 0 {
			messages = append(messages, strings.Join(parts, " - "))
		}
	}

	return strings.Join(messages, "; ")
}

func getProviderMessageID(response *models.WhatsAppResponse) string {
	if response == nil || len(response.Messages) == 0 {
		return ""
	}

	return response.Messages[0].ID
}

func validateSchedule(
	recipient string,
	template models.Template,
	scheduledAt time.Time,
) error {
	phonePattern := regexp.MustCompile(`^[1-9][0-9]{7,14}$`)

	if !phonePattern.MatchString(strings.TrimSpace(recipient)) {
		return fmt.Errorf("invalid recipient phone number")
	}

	if strings.TrimSpace(template.Name) == "" {
		return fmt.Errorf("template name is required")
	}

	if strings.TrimSpace(template.Language.Code) == "" {
		return fmt.Errorf("template language code is required")
	}

	if scheduledAt.IsZero() || !scheduledAt.After(time.Now()) {
		return fmt.Errorf("scheduled_at must be a future date and time")
	}

	return nil
}

func writeJSON(
	w http.ResponseWriter,
	statusCode int,
	data interface{},
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to write JSON response: %v", err)
	}
}

// GetMessageHistory retrieves only the authenticated merchant's message history.
func (h *WhatsAppHandler) GetMessageHistory(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"success": false,
			"message": "Method not allowed",
		})
		return
	}

	merchantID, ok := getMerchantID(w, r)
	if !ok {
		return
	}

	history, err := h.Repository.GetMessageHistoryByMerchantID(
		r.Context(),
		merchantID,
	)
	if err != nil {
		log.Printf("Failed to retrieve message history: %v", err)

		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Failed to retrieve message history",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"count":   len(history),
		"data":    history,
	})
}
