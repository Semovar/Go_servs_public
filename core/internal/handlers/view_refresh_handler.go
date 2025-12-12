package handlers

import (
	"core/internal/middleware"
	"core/internal/services"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type ViewRefreshHandler struct {
	service *services.ViewRefreshService
}

func NewViewRefreshHandler(service *services.ViewRefreshService) *ViewRefreshHandler {
	return &ViewRefreshHandler{service: service}
}

// RefreshAllViews обновляет все аналитические views (admin only)
func (h *ViewRefreshHandler) RefreshAllViews(w http.ResponseWriter, r *http.Request) {
	if err := h.service.RefreshAllViews(r.Context()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"success","message":"All views refreshed successfully"}`))
}

// RefreshUserViews обновляет views для текущего пользователя (on-demand)
func (h *ViewRefreshHandler) RefreshUserViews(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	if err := h.service.RefreshViewsForUser(r.Context(), tenantID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"success","message":"Views refreshed successfully"}`))
}

// RefreshViewsForUser обновляет views для указанного пользователя (admin only)
func (h *ViewRefreshHandler) RefreshViewsForUser(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "userID")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if err := h.service.RefreshViewsForUser(r.Context(), userID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"success","message":"Views refreshed successfully"}`))
}

