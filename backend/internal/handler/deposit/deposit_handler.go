package deposit

import (
	"encoding/json"
	"net/http"

	depositService "github.com/buddi/workshop/highlevel/backend/backend/internal/service/deposit"
	"github.com/buddi/workshop/highlevel/backend/backend/pkg/errors"
)

// Handler handles deposit HTTP requests
type Handler struct {
	service *depositService.Service
}

// NewHandler creates a new deposit handler
func NewHandler(service *depositService.Service) *Handler {
	return &Handler{service: service}
}

// HandleDeposit handles POST /api/deposit
func (h *Handler) HandleDeposit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req depositService.DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode, httpErr := errors.ToHTTPError(err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(httpErr)
		return
	}

	resp, err := h.service.Deposit(r.Context(), &req)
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
