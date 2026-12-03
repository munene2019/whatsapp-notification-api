package routes

import (
	"net/http"
	"strings"

	"whatsapp-notification-api/handlers"
	"whatsapp-notification-api/utils"
)

func RegisterRoutes(
	handler *handlers.WhatsAppHandler,
	merchantHandler *handlers.MerchantHandler,
	embeddedSignupHandler *handlers.EmbeddedSignupHandler,
) *http.ServeMux {

	mux := http.NewServeMux()

	// Temporary Meta Embedded Signup test page.
	mux.HandleFunc("/test/embedded-signup", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		http.ServeFile(w, r, "test/embedded-signup.html")
	})

	// Immediate messaging endpoints.
	mux.HandleFunc("/api/whatsapp/send", handler.Send)
	mux.HandleFunc("/api/whatsapp/bulk", handler.Bulk)
	mux.HandleFunc("/api/whatsapp/history", handler.GetMessageHistory)
	mux.HandleFunc("/api/whatsapp/webhook", handler.Webhook)

	// Scheduling endpoints.
	mux.HandleFunc("/api/whatsapp/schedule", handler.Schedule)
	mux.HandleFunc("/api/whatsapp/schedule/bulk", handler.ScheduleBulk)
	mux.HandleFunc("/api/whatsapp/scheduled", handler.GetScheduled)
	mux.HandleFunc("/api/whatsapp/scheduled/", handler.CancelScheduled)

	// Merchant management endpoint.
	mux.HandleFunc("/api/merchants", merchantHandler.CreateMerchant)

	// Merchant-specific endpoints.
	mux.HandleFunc("/api/merchants/", func(w http.ResponseWriter, r *http.Request) {

		// Connect a merchant's WhatsApp account through Meta Embedded Signup.
		if strings.HasSuffix(r.URL.Path, "/whatsapp/connect") {
			embeddedSignupHandler.ConnectWhatsApp(w, r)
			return
		}

		// Get a merchant's WhatsApp accounts.
		if strings.HasSuffix(r.URL.Path, "/whatsapp-accounts") {
			merchantHandler.GetWhatsAppAccounts(w, r)
			return
		}

		// Get merchant details.
		merchantHandler.GetMerchant(w, r)
	})

	// Health check.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			utils.ErrorResponse(w, http.StatusNotFound, "Endpoint not found")
			return
		}

		utils.JSONResponse(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"message": "WhatsApp Notification API is running",
		})
	})

	return mux
}
