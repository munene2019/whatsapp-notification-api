package routes

import (
	"net/http"
	"strings"

	"whatsapp-notification-api/handlers"
	"whatsapp-notification-api/middleware"
	"whatsapp-notification-api/repositories"
	"whatsapp-notification-api/utils"
)

func RegisterRoutes(
	handler *handlers.WhatsAppHandler,
	merchantHandler *handlers.MerchantHandler,
	embeddedSignupHandler *handlers.EmbeddedSignupHandler,
	templateHandler *handlers.WhatsAppTemplateHandler,
	merchantRepo *repositories.MerchantRepository,
) *http.ServeMux {

	mux := http.NewServeMux()

	// API-key authentication middleware.
	auth := middleware.APIKeyAuth(merchantRepo)

	// Temporary Meta Embedded Signup test page.
	mux.HandleFunc("/test/embedded-signup", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		http.ServeFile(w, r, "test/embedded-signup.html")
	})

	// Immediate messaging endpoints - API key required.
	mux.Handle("/api/whatsapp/send", auth(http.HandlerFunc(handler.Send)))
	mux.Handle("/api/whatsapp/bulk", auth(http.HandlerFunc(handler.Bulk)))
	mux.Handle("/api/whatsapp/history", auth(http.HandlerFunc(handler.GetMessageHistory)))

	// Incoming WhatsApp messages - API key required.
	mux.Handle(
		"/api/whatsapp/incoming",
		auth(http.HandlerFunc(handler.GetIncomingMessages)),
	)

	// Meta webhook - must remain public.
	mux.HandleFunc("/api/whatsapp/webhook", handler.Webhook)

	// Scheduling endpoints - API key required.
	mux.Handle("/api/whatsapp/schedule", auth(http.HandlerFunc(handler.Schedule)))
	mux.Handle("/api/whatsapp/schedule/bulk", auth(http.HandlerFunc(handler.ScheduleBulk)))
	mux.Handle("/api/whatsapp/scheduled", auth(http.HandlerFunc(handler.GetScheduled)))
	mux.Handle("/api/whatsapp/scheduled/", auth(http.HandlerFunc(handler.CancelScheduled)))

	// Merchant creation - temporarily public for development onboarding.
	mux.HandleFunc("/api/merchants", merchantHandler.CreateMerchant)

	// Merchant-specific endpoints - API key required.
	mux.Handle("/api/merchants/", auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Connect WhatsApp account through Meta Embedded Signup.
		if strings.HasSuffix(r.URL.Path, "/whatsapp/connect") {
			embeddedSignupHandler.ConnectWhatsApp(w, r)
			return
		}

		// WhatsApp message template endpoints.
		if strings.Contains(r.URL.Path, "/whatsapp-accounts/") &&
			strings.Contains(r.URL.Path, "/templates") {
			templateHandler.HandleTemplates(w, r)
			return
		}

		// Get a specific WhatsApp account.
		if strings.Contains(r.URL.Path, "/whatsapp-accounts/") {
			merchantHandler.GetWhatsAppAccount(w, r)
			return
		}

		// Get all WhatsApp accounts belonging to a merchant.
		if strings.HasSuffix(r.URL.Path, "/whatsapp-accounts") {
			merchantHandler.GetWhatsAppAccounts(w, r)
			return
		}

		// Get merchant details.
		merchantHandler.GetMerchant(w, r)
	})))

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
