package payment

import (
	"encoding/json"
	"net/http"

	paymentService "github.com/buddi/workshop/highlevel/backend/backend/internal/service/payment"
	"github.com/buddi/workshop/highlevel/backend/backend/pkg/errors"
)

// Handler handles payment HTTP requests
type Handler struct {
	service *paymentService.Service
}

// NewHandler creates a new payment handler
func NewHandler(service *paymentService.Service) *Handler {
	return &Handler{service: service}
}

// HandlePayment handles POST /api/payment
func (h *Handler) HandlePayment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req paymentService.PaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode, httpErr := errors.ToHTTPError(err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(httpErr)
		return
	}

	resp, err := h.service.Payment(r.Context(), &req)
	if err != nil {
		statusCode, httpErr := errors.ToHTTPError(err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(httpErr)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
