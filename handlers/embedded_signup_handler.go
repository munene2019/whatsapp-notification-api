package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"whatsapp-notification-api/services"
	"whatsapp-notification-api/utils"
)

type EmbeddedSignupHandler struct {
	MetaSignupService *services.MetaSignupService
}

func NewEmbeddedSignupHandler(
	metaSignupService *services.MetaSignupService,
) *EmbeddedSignupHandler {
	return &EmbeddedSignupHandler{
		MetaSignupService: metaSignupService,
	}
}

func (h *EmbeddedSignupHandler) ConnectWhatsApp(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Expected URL: /api/merchants/{id}/whatsapp/connect
	path := strings.TrimPrefix(r.URL.Path, "/api/merchants/")
	parts := strings.Split(path, "/")

	if len(parts) != 3 ||
		parts[1] != "whatsapp" ||
		parts[2] != "connect" {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid endpoint")
		return
	}

	merchantID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || merchantID <= 0 {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}

	// Limit request body to 1 MB.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req services.MetaSignupRequest

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Reject additional JSON values or trailing content.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		utils.ErrorResponse(w, http.StatusBadRequest, "Request must contain only one JSON object")
		return
	}

	req.MerchantID = merchantID

	account, err := h.MetaSignupService.ConnectMerchantWhatsApp(
		r.Context(),
		req,
	)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadGateway, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "WhatsApp account connected successfully",
		"account": account,
	})
}
