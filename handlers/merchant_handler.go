package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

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

	merchant, err = h.MerchantRepository.GetMerchantByID(r.Context(), id)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Merchant was created but could not be retrieved")
		return
	}

	utils.JSONResponse(w, http.StatusCreated, map[string]interface{}{
		"success":  true,
		"message":  "Merchant created successfully",
		"merchant": merchant,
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

	merchantID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || merchantID <= 0 {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}

	merchant, err := h.MerchantRepository.GetMerchantByID(
		r.Context(),
		merchantID,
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

	merchantID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || merchantID <= 0 {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}

	// Confirm that the merchant exists.
	_, err = h.MerchantRepository.GetMerchantByID(
		r.Context(),
		merchantID,
	)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, "Merchant not found")
		return
	}

	accounts, err := h.WhatsAppAccountRepository.GetAccountsByMerchantID(
		r.Context(),
		merchantID,
	)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve WhatsApp accounts")
		return
	}

	utils.JSONResponse(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"merchant_id": merchantID,
		"accounts":    accounts,
	})
}
