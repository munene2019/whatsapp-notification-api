package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"whatsapp-notification-api/middleware"
	"whatsapp-notification-api/services"
	"whatsapp-notification-api/utils"
)

type WhatsAppTemplateHandler struct {
	TemplateService *services.MetaTemplateService
}

func NewWhatsAppTemplateHandler(
	templateService *services.MetaTemplateService,
) *WhatsAppTemplateHandler {
	return &WhatsAppTemplateHandler{
		TemplateService: templateService,
	}
}

// Handles:
// POST /api/merchants/{merchantID}/whatsapp-accounts/{accountID}/templates
// GET  /api/merchants/{merchantID}/whatsapp-accounts/{accountID}/templates
// POST /api/merchants/{merchantID}/whatsapp-accounts/{accountID}/templates/sync
// GET  /api/merchants/{merchantID}/whatsapp-accounts/{accountID}/templates/approved
func (h *WhatsAppTemplateHandler) HandleTemplates(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Get authenticated merchant from API key.
	authenticatedMerchantID, ok := middleware.GetAuthenticatedMerchantID(r)
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, "Merchant authentication required")
		return
	}

	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")

	if len(parts) < 6 ||
		parts[0] != "api" ||
		parts[1] != "merchants" ||
		parts[3] != "whatsapp-accounts" ||
		parts[5] != "templates" {
		utils.ErrorResponse(w, http.StatusNotFound, "Endpoint not found")
		return
	}

	merchantID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || merchantID <= 0 {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}

	// Prevent access to another merchant's templates.
	if merchantID != authenticatedMerchantID {
		utils.ErrorResponse(w, http.StatusForbidden, "You cannot access another merchant's templates")
		return
	}

	accountID, err := strconv.ParseInt(parts[4], 10, 64)
	if err != nil || accountID <= 0 {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid WhatsApp account ID")
		return
	}

	if h.TemplateService == nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Template service is not configured")
		return
	}

	// Create a template.
	if len(parts) == 6 && r.Method == http.MethodPost {
		h.CreateTemplate(w, r, authenticatedMerchantID, accountID)
		return
	}

	// List all templates.
	if len(parts) == 6 && r.Method == http.MethodGet {
		h.ListTemplates(w, r, authenticatedMerchantID, accountID)
		return
	}

	// Synchronize templates from Meta.
	if len(parts) == 7 && parts[6] == "sync" && r.Method == http.MethodPost {
		h.SyncTemplates(w, r, authenticatedMerchantID, accountID)
		return
	}

	// List approved templates.
	if len(parts) == 7 && parts[6] == "approved" && r.Method == http.MethodGet {
		h.ListApprovedTemplates(w, r, authenticatedMerchantID, accountID)
		return
	}

	utils.ErrorResponse(w, http.StatusNotFound, "Endpoint not found")
}

func (h *WhatsAppTemplateHandler) CreateTemplate(
	w http.ResponseWriter,
	r *http.Request,
	merchantID int64,
	accountID int64,
) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var request services.CreateMetaTemplateRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	template, err := h.TemplateService.CreateTemplate(
		r.Context(),
		merchantID,
		accountID,
		request,
	)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusCreated, map[string]interface{}{
		"success":  true,
		"message":  "Template submitted to Meta successfully",
		"template": template,
	})
}

func (h *WhatsAppTemplateHandler) ListTemplates(
	w http.ResponseWriter,
	r *http.Request,
	merchantID int64,
	accountID int64,
) {
	templates, err := h.TemplateService.ListTemplates(
		r.Context(),
		merchantID,
		accountID,
	)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"templates": templates,
	})
}

func (h *WhatsAppTemplateHandler) SyncTemplates(
	w http.ResponseWriter,
	r *http.Request,
	merchantID int64,
	accountID int64,
) {
	count, err := h.TemplateService.SyncTemplates(
		r.Context(),
		merchantID,
		accountID,
	)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusOK, map[string]interface{}{
		"success":      true,
		"message":      "Templates synchronized successfully",
		"synced_count": count,
	})
}

func (h *WhatsAppTemplateHandler) ListApprovedTemplates(
	w http.ResponseWriter,
	r *http.Request,
	merchantID int64,
	accountID int64,
) {
	templates, err := h.TemplateService.ListApprovedTemplates(
		r.Context(),
		merchantID,
		accountID,
	)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"templates": templates,
	})
}
