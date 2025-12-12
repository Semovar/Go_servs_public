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

type BankHandler struct {
	service *services.BankService
	logger  *zap.Logger
}

func NewBankHandler(service *services.BankService, logger *zap.Logger) *BankHandler {
	return &BankHandler{
		service: service,
		logger:  logger,
	}
}

func (h *BankHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "tenant ID required", nil)
		return
	}

	var req struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required", nil)
		return
	}

	bank := &models.Bank{
		ID:       uuid.New(),
		TenantID: tenantID,
		Name:     req.Name,
	}

	if err := h.service.Create(r.Context(), bank); err != nil {
		// Log the actual error for debugging
		h.logger.Error("Failed to create bank",
			zap.Error(err),
			zap.String("tenant_id", tenantID.String()),
			zap.String("bank_name", req.Name),
		)

		// Check for unique constraint violation
		errStr := err.Error()
		if errStr == "duplicate key value violates unique constraint \"banks_tenant_id_name_key\"" ||
			strings.Contains(errStr, "duplicate key value violates unique constraint") {
			respondError(w, http.StatusConflict, "bank with this name already exists", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to create bank", err)
		return
	}

	respondJSON(w, http.StatusCreated, bank)
}

func (h *BankHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	banks, err := h.service.List(r.Context(), tenantID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list banks", err)
		return
	}

	respondJSON(w, http.StatusOK, banks)
}

func (h *BankHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid bank id", err)
		return
	}

	bank, err := h.service.GetByID(r.Context(), tenantID, id)
	if err != nil {
		if err.Error() == "bank not found" {
			respondError(w, http.StatusNotFound, "bank not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get bank", err)
		return
	}

	respondJSON(w, http.StatusOK, bank)
}

func (h *BankHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid bank id", err)
		return
	}

	var req struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required", nil)
		return
	}

	if err := h.service.Update(r.Context(), tenantID, id, req.Name); err != nil {
		if err.Error() == "bank not found" {
			respondError(w, http.StatusNotFound, "bank not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to update bank", err)
		return
	}

	bank, err := h.service.GetByID(r.Context(), tenantID, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get updated bank", err)
		return
	}

	respondJSON(w, http.StatusOK, bank)
}

func (h *BankHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid bank id", err)
		return
	}

	if err := h.service.Delete(r.Context(), tenantID, id); err != nil {
		if err.Error() == "bank not found" {
			respondError(w, http.StatusNotFound, "bank not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete bank", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

