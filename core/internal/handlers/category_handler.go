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

type CategoryHandler struct {
	service *services.CategoryService
	logger  *zap.Logger
}

func NewCategoryHandler(service *services.CategoryService, logger *zap.Logger) *CategoryHandler {
	return &CategoryHandler{
		service: service,
		logger:  logger,
	}
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	categories, err := h.service.List(r.Context(), tenantID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list categories", err)
		return
	}

	respondJSON(w, http.StatusOK, categories)
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		h.logger.Warn("tenant ID not found in context",
			zap.String("path", r.URL.Path),
			zap.String("method", r.Method),
		)
		respondError(w, http.StatusUnauthorized, "tenant ID required", nil)
		return
	}

	var req struct {
		Name             string     `json:"name"`
		Type             string     `json:"type"`
		Description      *string    `json:"description,omitempty"`
		SupercategoryID  *uuid.UUID `json:"supercategory_id,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("failed to decode request body",
			zap.Error(err),
			zap.String("tenant_id", tenantID.String()),
		)
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required", nil)
		return
	}

	h.logger.Debug("creating category",
		zap.String("tenant_id", tenantID.String()),
		zap.String("name", req.Name),
		zap.String("type", req.Type),
		zap.Bool("has_supercategory_id", req.SupercategoryID != nil),
	)

	category := &models.Category{
		ID:              uuid.New(),
		TenantID:        tenantID,
		Name:            req.Name,
		Type:            req.Type,
		Description:     req.Description,
		SupercategoryID: req.SupercategoryID,
	}

	if err := h.service.Create(r.Context(), category); err != nil {
		// Check for unique constraint violation
		errStr := err.Error()
		if strings.Contains(errStr, "duplicate key value violates unique constraint") {
			respondError(w, http.StatusConflict, "category with this name and type already exists", err)
			return
		}
		
		h.logger.Error("failed to create category",
			zap.Error(err),
			zap.String("tenant_id", tenantID.String()),
			zap.String("name", req.Name),
			zap.String("type", req.Type),
		)
		respondError(w, http.StatusInternalServerError, "failed to create category", err)
		return
	}

	respondJSON(w, http.StatusCreated, category)
}

func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid category id", err)
		return
	}

	category, err := h.service.GetByID(r.Context(), tenantID, id)
	if err != nil {
		if err.Error() == "category not found" {
			respondError(w, http.StatusNotFound, "category not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get category", err)
		return
	}

	respondJSON(w, http.StatusOK, category)
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid category id", err)
		return
	}

	var req struct {
		Name             string     `json:"name"`
		Type             string     `json:"type"`
		Description      *string    `json:"description,omitempty"`
		SupercategoryID  *uuid.UUID `json:"supercategory_id,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	category := &models.Category{
		ID:              id,
		TenantID:        tenantID,
		Name:            req.Name,
		Type:            req.Type,
		Description:     req.Description,
		SupercategoryID: req.SupercategoryID,
	}

	if err := h.service.Update(r.Context(), tenantID, id, category); err != nil {
		if err.Error() == "category not found" {
			respondError(w, http.StatusNotFound, "category not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to update category", err)
		return
	}

	updatedCategory, err := h.service.GetByID(r.Context(), tenantID, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get updated category", err)
		return
	}

	respondJSON(w, http.StatusOK, updatedCategory)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid category id", err)
		return
	}

	if err := h.service.Delete(r.Context(), tenantID, id); err != nil {
		if err.Error() == "category not found" {
			respondError(w, http.StatusNotFound, "category not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete category", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Supercategory handlers

func (h *CategoryHandler) CreateSupercategory(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := middleware.GetTenantID(r.Context())
	if !ok {
		h.logger.Warn("tenant ID not found in context",
			zap.String("path", r.URL.Path),
			zap.String("method", r.Method),
		)
		respondError(w, http.StatusUnauthorized, "tenant ID required", nil)
		return
	}

	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("failed to decode request body",
			zap.Error(err),
			zap.String("tenant_id", tenantID.String()),
		)
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Trim name and validate
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required", nil)
		return
	}

	// Trim description if provided
	if req.Description != nil {
		trimmed := strings.TrimSpace(*req.Description)
		if trimmed == "" {
			req.Description = nil
		} else {
			req.Description = &trimmed
		}
	}

	h.logger.Debug("creating supercategory",
		zap.String("tenant_id", tenantID.String()),
		zap.String("name", req.Name),
		zap.Bool("has_description", req.Description != nil),
	)

	supercategory := &models.Supercategory{
		ID:          uuid.New(),
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.service.CreateSupercategory(r.Context(), supercategory); err != nil {
		// Check for unique constraint violation
		errStr := err.Error()
		if strings.Contains(errStr, "duplicate key value violates unique constraint") ||
			strings.Contains(errStr, "UNIQUE constraint failed") {
			respondError(w, http.StatusConflict, "Надкатегория с таким названием уже существует", err)
			return
		}
		
		h.logger.Error("failed to create supercategory",
			zap.Error(err),
			zap.String("tenant_id", tenantID.String()),
			zap.String("name", req.Name),
			zap.String("error_string", errStr),
		)
		respondError(w, http.StatusInternalServerError, "Не удалось создать надкатегорию", err)
		return
	}

	respondJSON(w, http.StatusCreated, supercategory)
}

func (h *CategoryHandler) GetSupercategoryByID(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid supercategory id", err)
		return
	}

	supercategory, err := h.service.GetSupercategoryByID(r.Context(), tenantID, id)
	if err != nil {
		if err.Error() == "supercategory not found" {
			respondError(w, http.StatusNotFound, "supercategory not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get supercategory", err)
		return
	}

	respondJSON(w, http.StatusOK, supercategory)
}

func (h *CategoryHandler) UpdateSupercategory(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid supercategory id", err)
		return
	}

	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	supercategory := &models.Supercategory{
		ID:          id,
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.service.UpdateSupercategory(r.Context(), tenantID, id, supercategory); err != nil {
		if err.Error() == "supercategory not found" {
			respondError(w, http.StatusNotFound, "supercategory not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to update supercategory", err)
		return
	}

	updatedSupercategory, err := h.service.GetSupercategoryByID(r.Context(), tenantID, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get updated supercategory", err)
		return
	}

	respondJSON(w, http.StatusOK, updatedSupercategory)
}

func (h *CategoryHandler) DeleteSupercategory(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid supercategory id", err)
		return
	}

	if err := h.service.DeleteSupercategory(r.Context(), tenantID, id); err != nil {
		if err.Error() == "supercategory not found" {
			respondError(w, http.StatusNotFound, "supercategory not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete supercategory", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *CategoryHandler) ListSupercategories(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	supercategories, err := h.service.ListSupercategories(r.Context(), tenantID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list supercategories", err)
		return
	}

	respondJSON(w, http.StatusOK, supercategories)
}

