package handlers

import (
	"core/internal/middleware"
	"core/internal/models"
	"core/internal/services"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type MLHandler struct {
	transactionService *services.TransactionService
	logger             *zap.Logger
}

func NewMLHandler(transactionService *services.TransactionService, logger *zap.Logger) *MLHandler {
	return &MLHandler{
		transactionService: transactionService,
		logger:             logger,
	}
}

func (h *MLHandler) Classify(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	idStr := chi.URLParam(r, "id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid transaction ID", err)
		return
	}

	var req struct {
		PredictedCategoryID *uuid.UUID `json:"predicted_category_id"`
		PredictedConfidence *float64   `json:"predicted_confidence"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Update with predicted category
	// Transaction existence will be checked by Update method
	patch := models.TransactionPatch{
		PredictedCategoryID: req.PredictedCategoryID,
		PredictedConfidence: req.PredictedConfidence,
	}

	updated, err := h.transactionService.Update(r.Context(), tenantID, id, &patch)
	if err != nil {
		// Check if error is "transaction not found" to return 404 instead of 500
		if strings.Contains(err.Error(), "transaction not found") {
			respondError(w, http.StatusNotFound, "transaction not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to update transaction", err)
		return
	}

	respondJSON(w, http.StatusOK, updated)
}

