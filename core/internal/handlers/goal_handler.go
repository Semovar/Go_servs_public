package handlers

import (
	"core/internal/middleware"
	"core/internal/models"
	"core/internal/services"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type GoalHandler struct {
	service *services.GoalService
	logger  *zap.Logger
}

func NewGoalHandler(service *services.GoalService, logger *zap.Logger) *GoalHandler {
	return &GoalHandler{
		service: service,
		logger:  logger,
	}
}

func (h *GoalHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	var req models.GoalCreate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Валидация обязательных полей
	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required", nil)
		return
	}
	if req.TargetAmount <= 0 {
		respondError(w, http.StatusBadRequest, "target_amount must be greater than 0", nil)
		return
	}
	if req.StartDate.IsZero() {
		respondError(w, http.StatusBadRequest, "start_date is required", nil)
		return
	}

	goal, err := h.service.Create(r.Context(), tenantID, &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create goal", err)
		return
	}

	respondJSON(w, http.StatusCreated, goal)
}

func (h *GoalHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	goals, err := h.service.List(r.Context(), tenantID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list goals", err)
		return
	}

	respondJSON(w, http.StatusOK, goals)
}

func (h *GoalHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "tenant ID required", nil)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid goal id", err)
		return
	}

	goal, err := h.service.GetByID(r.Context(), tenantID, id)
	if err != nil {
		if err.Error() == "goal not found" {
			respondError(w, http.StatusNotFound, "goal not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get goal", err)
		return
	}

	respondJSON(w, http.StatusOK, goal)
}

func (h *GoalHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "tenant ID required", nil)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid goal id", err)
		return
	}

	var req models.GoalCreate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Get existing goal to preserve current_balance
	existingGoal, err := h.service.GetByID(r.Context(), tenantID, id)
	if err != nil {
		if err.Error() == "goal not found" {
			respondError(w, http.StatusNotFound, "goal not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get goal", err)
		return
	}

	goal := &models.Goal{
		ID:            id,
		TenantID:      tenantID,
		Name:          req.Name,
		TargetAmount:  req.TargetAmount,
		StartDate:     req.StartDate,
		EndDate:       req.EndDate,
		CurrentBalance: existingGoal.CurrentBalance, // Preserve current balance
		AccountID:     req.AccountID,
		InterestRate:  req.InterestRate,
		Description:   req.Description,
	}

	if err := h.service.Update(r.Context(), tenantID, id, goal); err != nil {
		if err.Error() == "goal not found" {
			respondError(w, http.StatusNotFound, "goal not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to update goal", err)
		return
	}

	updatedGoal, err := h.service.GetByID(r.Context(), tenantID, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get updated goal", err)
		return
	}

	respondJSON(w, http.StatusOK, updatedGoal)
}

func (h *GoalHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "tenant ID required", nil)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid goal id", err)
		return
	}

	if err := h.service.Delete(r.Context(), tenantID, id); err != nil {
		if err.Error() == "goal not found" {
			respondError(w, http.StatusNotFound, "goal not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete goal", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *GoalHandler) GetContributions(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	goalIDStr := chi.URLParam(r, "id")

	goalID, err := uuid.Parse(goalIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid goal ID", err)
		return
	}

	contributions, err := h.service.GetContributions(r.Context(), tenantID, goalID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get contributions", err)
		return
	}

	respondJSON(w, http.StatusOK, contributions)
}

