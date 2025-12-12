package handlers

import (
	"core/internal/middleware"
	"core/internal/models"
	"core/internal/services"
	"core/pkg/period"
	"net/http"
	"strconv"
	"time"

	"go.uber.org/zap"
)

type AnalyticsHandler struct {
	service *services.AnalyticsService
	logger  *zap.Logger
}

func NewAnalyticsHandler(service *services.AnalyticsService, logger *zap.Logger) *AnalyticsHandler {
	return &AnalyticsHandler{
		service: service,
		logger:  logger,
	}
}

func (h *AnalyticsHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	filter := h.parseAnalyticsFilter(r)

	summary, err := h.service.GetSummary(r.Context(), tenantID, filter)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get summary", err)
		return
	}

	respondJSON(w, http.StatusOK, summary)
}

func (h *AnalyticsHandler) GetCategoryAggregation(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	filter := h.parseAnalyticsFilter(r)

	aggregations, err := h.service.GetCategoryAggregation(r.Context(), tenantID, filter)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get category aggregation", err)
		return
	}

	respondJSON(w, http.StatusOK, aggregations)
}

func (h *AnalyticsHandler) GetMonthlyTrends(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	filter := h.parseAnalyticsFilter(r)

	trends, err := h.service.GetMonthlyTrends(r.Context(), tenantID, filter)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get monthly trends", err)
		return
	}

	respondJSON(w, http.StatusOK, trends)
}

func (h *AnalyticsHandler) GetTopCategories(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	filter := h.parseAnalyticsFilter(r)

	// Get limit from query params (default 10)
	limit := 10
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// Get category type (income/expense)
	categoryType := r.URL.Query().Get("type")

	topCategories, err := h.service.GetTopCategories(r.Context(), tenantID, filter, limit, categoryType)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get top categories", err)
		return
	}

	respondJSON(w, http.StatusOK, topCategories)
}

// parseAnalyticsFilter парсит query параметры в AnalyticsFilter с поддержкой периодов
func (h *AnalyticsHandler) parseAnalyticsFilter(r *http.Request) models.AnalyticsFilter {
	filter := models.AnalyticsFilter{}

	// Поддержка периодов (week, month, quarter, year)
	if periodStr := r.URL.Query().Get("period"); periodStr != "" {
		periodType := period.ParsePeriodType(periodStr)
		if periodType != period.PeriodCustom {
			from, to := period.GetDateRange(periodType)
			filter.From = &from
			filter.To = &to
			return filter
		}
	}

	// Если период не указан или custom, используем from/to
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if f, err := time.Parse("2006-01-02", fromStr); err == nil {
			filter.From = &f
		}
	}

	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := time.Parse("2006-01-02", toStr); err == nil {
			filter.To = &t
		}
	}

	if minAmountStr := r.URL.Query().Get("min_amount"); minAmountStr != "" {
		if m, err := strconv.ParseFloat(minAmountStr, 64); err == nil {
			filter.MinAmount = &m
		}
	}

	if maxAmountStr := r.URL.Query().Get("max_amount"); maxAmountStr != "" {
		if m, err := strconv.ParseFloat(maxAmountStr, 64); err == nil {
			filter.MaxAmount = &m
		}
	}

	return filter
}

func (h *AnalyticsHandler) GetAccountAggregation(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	filter := h.parseAnalyticsFilter(r)

	aggregations, err := h.service.GetAccountAggregation(r.Context(), tenantID, filter)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get account aggregation", err)
		return
	}

	respondJSON(w, http.StatusOK, aggregations)
}

func (h *AnalyticsHandler) GetBankAggregation(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())

	filter := h.parseAnalyticsFilter(r)

	aggregations, err := h.service.GetBankAggregation(r.Context(), tenantID, filter)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get bank aggregation", err)
		return
	}

	respondJSON(w, http.StatusOK, aggregations)
}

