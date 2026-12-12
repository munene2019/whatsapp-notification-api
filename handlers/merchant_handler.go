package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"whatsapp-notification-api/middleware"
	"whatsapp-notification-api/models"
	"whatsapp-notification-api/repositories"
	"whatsapp-notification-api/utils"
)

type MerchantHandler struct {
	MerchantRepository        *repositories.MerchantRepository
	WhatsAppAccountRepository *repositories.WhatsAppAccountRepository
}

func NewMerchantHandler(
	merchantRepository *repositories.MerchantRepository,
	whatsAppAccountRepository *repositories.WhatsAppAccountRepository,
) *MerchantHandler {
	return &MerchantHandler{
		MerchantRepository:        merchantRepository,
		WhatsAppAccountRepository: whatsAppAccountRepository,
	}
}

// POST /api/merchants
func (h *MerchantHandler) CreateMerchant(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var request struct {
		BusinessName string `json:"business_name"`
		Email        string `json:"email"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	request.BusinessName = strings.TrimSpace(request.BusinessName)
	request.Email = strings.TrimSpace(request.Email)

	if request.BusinessName == "" {
		utils.ErrorResponse(w, http.StatusBadRequest, "Business name is required")
		return
	}

	merchant := &models.Merchant{
		BusinessName: request.BusinessName,
		Email:        request.Email,
		Status:       "active",
	}

	id, err := h.MerchantRepository.CreateMerchant(r.Context(), merchant)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Failed to create merchant")
		return
	}

	apiKey, err := h.MerchantRepository.GenerateAPIKey(r.Context(), id)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError,
			"Merchant created but API key generation failed")
		return
	}

	merchant, err = h.MerchantRepository.GetMerchantByID(r.Context(), id)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError,
			"Merchant created but could not be retrieved")
		return
	}

	utils.JSONResponse(w, http.StatusCreated, map[string]interface{}{
		"success":  true,
		"message":  "Merchant created successfully. Save your API key securely.",
		"merchant": merchant,
		"api_key":  apiKey,
	})
}

// GET /api/merchants/{id}
func (h *MerchantHandler) GetMerchant(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/merchants/")
	parts := strings.Split(strings.Trim(path, "/"), "/")

	if len(parts) != 1 {
		utils.ErrorResponse(w, http.StatusNotFound, "Endpoint not found")
		return
	}

	requestedID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || requestedID <= 0 {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}

	authenticatedID, ok := middleware.GetAuthenticatedMerchantID(r)
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	if requestedID != authenticatedID {
		utils.ErrorResponse(w, http.StatusForbidden, "Access denied")
		return
	}

	merchant, err := h.MerchantRepository.GetMerchantByID(
		r.Context(),
		authenticatedID,
	)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, "Merchant not found")
		return
	}

	utils.JSONResponse(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"merchant": merchant,
	})
}

// GET /api/merchants/{id}/whatsapp-accounts
func (h *MerchantHandler) GetWhatsAppAccounts(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/merchants/")
	parts := strings.Split(strings.Trim(path, "/"), "/")

	if len(parts) != 2 || parts[1] != "whatsapp-accounts" {
		utils.ErrorResponse(w, http.StatusNotFound, "Endpoint not found")
		return
	}

	requestedID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || requestedID <= 0 {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}

	authenticatedID, ok := middleware.GetAuthenticatedMerchantID(r)
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	if requestedID != authenticatedID {
		utils.ErrorResponse(w, http.StatusForbidden, "Access denied")
		return
	}

	accounts, err := h.WhatsAppAccountRepository.GetAccountsByMerchantID(
		r.Context(),
		authenticatedID,
	)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError,
			"Failed to retrieve WhatsApp accounts")
		return
	}

	utils.JSONResponse(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"merchant_id": authenticatedID,
		"accounts":    accounts,
	})
}

// GET /api/merchants/{id}/whatsapp-accounts/{account_id}
func (h *MerchantHandler) GetWhatsAppAccount(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/merchants/")
	parts := strings.Split(strings.Trim(path, "/"), "/")

	if len(parts) != 3 || parts[1] != "whatsapp-accounts" {
		utils.ErrorResponse(w, http.StatusNotFound, "Endpoint not found")
		return
	}

	requestedMerchantID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || requestedMerchantID <= 0 {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}

	accountID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || accountID <= 0 {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid WhatsApp account ID")
		return
	}

	authenticatedID, ok := middleware.GetAuthenticatedMerchantID(r)
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	if requestedMerchantID != authenticatedID {
		utils.ErrorResponse(w, http.StatusForbidden, "Access denied")
		return
	}

	account, err := h.WhatsAppAccountRepository.GetWhatsAppAccountByMerchantID(
		r.Context(),
		accountID,
		authenticatedID,
	)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, "WhatsApp account not found")
		return
	}

	utils.JSONResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"account": account,
	})
}
