package handlers

import (
	"core/internal/middleware"
	"core/internal/services"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type CalculatorHandler struct {
	service *services.CalculatorService
	logger  *zap.Logger
}

func NewCalculatorHandler(service *services.CalculatorService, logger *zap.Logger) *CalculatorHandler {
	return &CalculatorHandler{
		service: service,
		logger:  logger,
	}
}

// ListCalculators возвращает список доступных калькуляторов
func (h *CalculatorHandler) ListCalculators(w http.ResponseWriter, r *http.Request) {
	calculators := h.service.ListCalculators()
	respondJSON(w, http.StatusOK, calculators)
}

// Calculate выполняет расчет
func (h *CalculatorHandler) Calculate(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := middleware.GetTenantID(r.Context())
	calculatorName := chi.URLParam(r, "name")

	var params map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	h.logger.Info("calculator request",
		zap.String("tenant_id", tenantID.String()),
		zap.String("calculator", calculatorName),
	)

	result, err := h.service.Calculate(r.Context(), calculatorName, params)
	if err != nil {
		respondError(w, http.StatusBadRequest, "calculation failed", err)
		return
	}

	respondJSON(w, http.StatusOK, result)
}
