package handlers

import (
	"core/internal/middleware"
	"core/internal/models"
	"core/internal/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AccountHandler struct {
	service *services.AccountService
	logger  *zap.Logger
}

func NewAccountHandler(service *services.AccountService, logger *zap.Logger) *AccountHandler {
	return &AccountHandler{
		service: service,
		logger:  logger,
	}
}

func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	var account struct {
		AccountName string    `json:"account_name"`
		BankID      uuid.UUID `json:"bank_id"`
		AccountType string    `json:"account_type"`
		CreditLimit *float64  `json:"credit_limit,omitempty"`
		InterestRate *float64 `json:"interest_rate,omitempty"`
		Description *string   `json:"description,omitempty"`
		Currency    string    `json:"currency,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&account); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Set default currency if not provided
	currency := account.Currency
	if currency == "" {
		currency = "RUB"
	}

	acc := &models.Account{
		ID:           uuid.New(),
		TenantID:     tenantID,
		AccountName:  account.AccountName,
		BankID:       account.BankID,
		AccountType:  account.AccountType,
		CreditLimit:  account.CreditLimit,
		InterestRate: account.InterestRate,
		Description:  account.Description,
		Currency:     currency,
	}

	if err := h.service.Create(r.Context(), acc); err != nil {
		h.logger.Error("failed to create account", zap.Error(err))
		respondError(w, http.StatusInternalServerError, "failed to create account", err)
		return
	}

	respondJSON(w, http.StatusCreated, acc)
}

func (h *AccountHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	limit := 50
	offset := 0

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	accounts, err := h.service.List(r.Context(), tenantID, limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list accounts", err)
		return
	}

	respondJSON(w, http.StatusOK, accounts)
}

func (h *AccountHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid account id", err)
		return
	}

	account, err := h.service.GetByID(r.Context(), tenantID, id)
	if err != nil {
		if err.Error() == "account not found" {
			respondError(w, http.StatusNotFound, "account not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get account", err)
		return
	}

	respondJSON(w, http.StatusOK, account)
}

func (h *AccountHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid account id", err)
		return
	}

	var req struct {
		AccountName string    `json:"account_name"`
		BankID      uuid.UUID `json:"bank_id"`
		AccountType string    `json:"account_type"`
		CreditLimit *float64  `json:"credit_limit,omitempty"`
		InterestRate *float64 `json:"interest_rate,omitempty"`
		Description *string   `json:"description,omitempty"`
		Currency    string    `json:"currency,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Set default currency if not provided
	currency := req.Currency
	if currency == "" {
		currency = "RUB"
	}

	account := &models.Account{
		ID:           id,
		TenantID:     tenantID,
		AccountName:  req.AccountName,
		BankID:       req.BankID,
		AccountType:  req.AccountType,
		CreditLimit:  req.CreditLimit,
		InterestRate: req.InterestRate,
		Description:  req.Description,
		Currency:     currency,
	}

	if err := h.service.Update(r.Context(), tenantID, id, account); err != nil {
		if err.Error() == "account not found" {
			respondError(w, http.StatusNotFound, "account not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to update account", err)
		return
	}

	updatedAccount, err := h.service.GetByID(r.Context(), tenantID, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get updated account", err)
		return
	}

	respondJSON(w, http.StatusOK, updatedAccount)
}

func (h *AccountHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid account id", err)
		return
	}

	if err := h.service.Delete(r.Context(), tenantID, id); err != nil {
		if err.Error() == "account not found" {
			respondError(w, http.StatusNotFound, "account not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete account", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

