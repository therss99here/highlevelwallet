package balance

import (
	"encoding/json"
	"net/http"

	balanceService "github.com/buddi/workshop/highlevel/backend/backend/internal/service/balance"
	"github.com/buddi/workshop/highlevel/backend/backend/pkg/errors"
)

// Handler handles balance HTTP requests
type Handler struct {
	service *balanceService.Service
}

// NewHandler creates a new balance handler
func NewHandler(service *balanceService.Service) *Handler {
	return &Handler{service: service}
}

// HandleGetBalance handles GET /api/balance
func (h *Handler) HandleGetBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	resp, err := h.service.GetBalance(r.Context())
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
