package calculators

import (
	"context"
	"fmt"
)

// Calculator интерфейс для всех калькуляторов
type Calculator interface {
	// Name возвращает имя калькулятора
	Name() string
	
	// Description возвращает описание калькулятора
	Description() string
	
	// Calculate выполняет расчет с заданными параметрами
	Calculate(ctx context.Context, params map[string]interface{}) (interface{}, error)
	
	// ValidateParams проверяет корректность параметров
	ValidateParams(params map[string]interface{}) error
	
	// GetParamSchema возвращает схему параметров (для UI)
	GetParamSchema() []ParamDefinition
}

// ParamDefinition описывает параметр калькулятора
type ParamDefinition struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"` // "number", "string", "boolean", "date"
	Required    bool        `json:"required"`
	Description string      `json:"description"`
	Default     interface{} `json:"default,omitempty"`
	Min         *float64    `json:"min,omitempty"`
	Max         *float64    `json:"max,omitempty"`
	Options     []string    `json:"options,omitempty"` // Для enum типов
}

// Registry реестр калькуляторов
type Registry struct {
	calculators map[string]Calculator
}

// NewRegistry создает новый реестр калькуляторов
func NewRegistry() *Registry {
	return &Registry{
		calculators: make(map[string]Calculator),
	}
}

// Register регистрирует калькулятор
func (r *Registry) Register(calc Calculator) error {
	name := calc.Name()
	if _, exists := r.calculators[name]; exists {
		return fmt.Errorf("calculator %s already registered", name)
	}
	r.calculators[name] = calc
	return nil
}

// Get возвращает калькулятор по имени
func (r *Registry) Get(name string) (Calculator, error) {
	calc, exists := r.calculators[name]
	if !exists {
		return nil, fmt.Errorf("calculator %s not found", name)
	}
	return calc, nil
}

// List возвращает список всех зарегистрированных калькуляторов
func (r *Registry) List() []CalculatorInfo {
	result := make([]CalculatorInfo, 0, len(r.calculators))
	for _, calc := range r.calculators {
		result = append(result, CalculatorInfo{
			Name:        calc.Name(),
			Description: calc.Description(),
			Params:      calc.GetParamSchema(),
		})
	}
	return result
}

// CalculatorInfo информация о калькуляторе
type CalculatorInfo struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Params      []ParamDefinition `json:"params"`
}

// Calculate выполняет расчет с указанным калькулятором
func (r *Registry) Calculate(ctx context.Context, name string, params map[string]interface{}) (interface{}, error) {
	calc, err := r.Get(name)
	if err != nil {
		return nil, err
	}
	
	if err := calc.ValidateParams(params); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	
	return calc.Calculate(ctx, params)
}
