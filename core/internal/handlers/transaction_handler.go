package handlers

import (
	"core/internal/middleware"
	"core/internal/models"
	"core/internal/services"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TransactionHandler struct {
	service *services.TransactionService
	logger  *zap.Logger
}

func NewTransactionHandler(service *services.TransactionService, logger *zap.Logger) *TransactionHandler {
	return &TransactionHandler{
		service: service,
		logger:  logger,
	}
}

func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	var req models.TransactionCreate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	tx, err := h.service.Create(r.Context(), tenantID, &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create transaction", err)
		return
	}

	respondJSON(w, http.StatusCreated, tx)
}

func (h *TransactionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	idStr := chi.URLParam(r, "id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid transaction ID", err)
		return
	}

	tx, err := h.service.GetByID(r.Context(), tenantID, id)
	if err != nil {
		respondError(w, http.StatusNotFound, "transaction not found", err)
		return
	}

	respondJSON(w, http.StatusOK, tx)
}

func (h *TransactionHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		h.logger.Error("tenant ID not found in context")
		respondError(w, http.StatusUnauthorized, "tenant ID required", nil)
		return
	}

	filter := models.TransactionFilter{
		Limit:  50,
		Offset: 0,
	}

	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if from, err := time.Parse("2006-01-02", fromStr); err == nil {
			filter.From = &from
		} else {
			h.logger.Warn("failed to parse 'from' date parameter",
				zap.String("value", fromStr),
				zap.Error(err),
			)
		}
	}

	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if to, err := time.Parse("2006-01-02", toStr); err == nil {
			filter.To = &to
		} else {
			h.logger.Warn("failed to parse 'to' date parameter",
				zap.String("value", toStr),
				zap.Error(err),
			)
		}
	}

	if accountIDStr := r.URL.Query().Get("account_id"); accountIDStr != "" {
		if accountID, err := uuid.Parse(accountIDStr); err == nil {
			filter.AccountID = &accountID
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filter.Limit = limit
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil {
			filter.Offset = offset
		}
	}

	h.logger.Info("listing transactions",
		zap.String("tenant_id", tenantID.String()),
		zap.Any("filter", filter),
		zap.String("from", r.URL.Query().Get("from")),
		zap.String("to", r.URL.Query().Get("to")),
		zap.String("path", r.URL.Path),
		zap.String("raw_query", r.URL.RawQuery),
		zap.String("method", r.Method),
	)

	transactions, total, err := h.service.List(r.Context(), tenantID, filter)
	if err != nil {
		h.logger.Error("failed to list transactions",
			zap.Error(err),
			zap.String("tenant_id", tenantID.String()),
			zap.Any("filter", filter),
			zap.String("error_message", err.Error()),
		)
		respondError(w, http.StatusInternalServerError, "failed to list transactions", err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"items":  transactions,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}

func (h *TransactionHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	idStr := chi.URLParam(r, "id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid transaction ID", err)
		return
	}

	var patch models.TransactionPatch
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	tx, err := h.service.Update(r.Context(), tenantID, id, &patch)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to update transaction", err)
		return
	}

	respondJSON(w, http.StatusOK, tx)
}

func (h *TransactionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	idStr := chi.URLParam(r, "id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid transaction ID", err)
		return
	}

	if err := h.service.Delete(r.Context(), tenantID, id); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to delete transaction", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TransactionHandler) BatchCreate(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	var req struct {
		ClientRequestID string                      `json:"client_request_id"`
		Transactions    []*models.TransactionCreate `json:"transactions"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	jobID, err := h.service.BatchCreate(r.Context(), tenantID, req.ClientRequestID, req.Transactions)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create batch transactions", err)
		return
	}

	respondJSON(w, http.StatusAccepted, map[string]string{
		"job_id": jobID,
	})
}



