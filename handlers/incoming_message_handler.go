package handlers

import (
	"net/http"
	"strconv"

	"whatsapp-notification-api/middleware"
	"whatsapp-notification-api/repositories"
	"whatsapp-notification-api/utils"
)

// GetIncomingMessages retrieves incoming WhatsApp messages
// belonging only to the authenticated merchant.
func (h *WhatsAppHandler) GetIncomingMessages(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		utils.ErrorResponse(
			w,
			http.StatusMethodNotAllowed,
			"Method not allowed",
		)
		return
	}

	merchantID, ok := middleware.GetAuthenticatedMerchantID(r)
	if !ok {
		utils.ErrorResponse(
			w,
			http.StatusUnauthorized,
			"Authenticated merchant not found",
		)
		return
	}

	if h.IncomingRepository == nil {
		utils.ErrorResponse(
			w,
			http.StatusInternalServerError,
			"Incoming message repository is unavailable",
		)
		return
	}

	var messages []repositories.IncomingMessage
	var err error
	var accountIDResponse interface{}

	accountIDParam := r.URL.Query().Get("whatsapp_account_id")

	if accountIDParam != "" {
		accountID, parseErr := strconv.ParseInt(accountIDParam, 10, 64)
		if parseErr != nil || accountID <= 0 {
			utils.ErrorResponse(
				w,
				http.StatusBadRequest,
				"Invalid whatsapp_account_id",
			)
			return
		}

		accountIDResponse = accountID

		messages, err = h.IncomingRepository.GetByMerchantIDAndAccountID(
			r.Context(),
			merchantID,
			accountID,
		)
	} else {
		messages, err = h.IncomingRepository.GetByMerchantID(
			r.Context(),
			merchantID,
		)
	}

	if err != nil {
		utils.ErrorResponse(
			w,
			http.StatusInternalServerError,
			"Failed to retrieve incoming messages",
		)
		return
	}

	utils.JSONResponse(
		w,
		http.StatusOK,
		map[string]interface{}{
			"success":             true,
			"merchant_id":         merchantID,
			"whatsapp_account_id": accountIDResponse,
			"count":               len(messages),
			"messages":            messages,
		},
	)
}
