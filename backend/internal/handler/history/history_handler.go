package history

import (
	"encoding/json"
	"net/http"
	"strconv"

	historyService "github.com/buddi/workshop/highlevel/backend/backend/internal/service/history"
	"github.com/buddi/workshop/highlevel/backend/backend/pkg/errors"
)

// Handler handles history HTTP requests
type Handler struct {
	service *historyService.Service
}

// NewHandler creates a new history handler
func NewHandler(service *historyService.Service) *Handler {
	return &Handler{service: service}
}

// HandleGetHistory handles GET /api/transactions
func (h *Handler) HandleGetHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	limit := 50
	offset := 0

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	resp, err := h.service.GetHistory(r.Context(), limit, offset)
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
