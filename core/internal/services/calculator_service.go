package services

import (
	"context"
	"core/internal/calculators"
	
	"go.uber.org/zap"
)

// CalculatorService сервис для работы с калькуляторами
type CalculatorService struct {
	registry *calculators.Registry
	logger   *zap.Logger
}

// NewCalculatorService создает новый сервис калькуляторов
func NewCalculatorService(logger *zap.Logger) *CalculatorService {
	registry := calculators.NewRegistry()
	
	// Регистрируем доступные калькуляторы
	registry.Register(calculators.NewCreditCalculator())
	// Здесь можно добавить другие калькуляторы
	
	return &CalculatorService{
		registry: registry,
		logger:   logger,
	}
}

// ListCalculators возвращает список доступных калькуляторов
func (s *CalculatorService) ListCalculators() []calculators.CalculatorInfo {
	return s.registry.List()
}

// Calculate выполняет расчет
func (s *CalculatorService) Calculate(ctx context.Context, name string, params map[string]interface{}) (interface{}, error) {
	s.logger.Info("calculating",
		zap.String("calculator", name),
		zap.Any("params", params),
	)
	
	result, err := s.registry.Calculate(ctx, name, params)
	if err != nil {
		s.logger.Error("calculation failed",
			zap.String("calculator", name),
			zap.Error(err),
		)
		return nil, err
	}
	
	return result, nil
}
