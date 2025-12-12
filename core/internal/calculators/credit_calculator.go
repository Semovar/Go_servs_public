package calculators

import (
	"context"
	"fmt"
	"math"
)

// CreditCalculator калькулятор кредитов
type CreditCalculator struct{}

// NewCreditCalculator создает новый калькулятор кредитов
func NewCreditCalculator() *CreditCalculator {
	return &CreditCalculator{}
}

func (c *CreditCalculator) Name() string {
	return "credit"
}

func (c *CreditCalculator) Description() string {
	return "Калькулятор кредитов: аннуитетные и дифференцированные платежи"
}

func (c *CreditCalculator) GetParamSchema() []ParamDefinition {
	return []ParamDefinition{
		{
			Name:        "amount",
			Type:        "number",
			Required:    true,
			Description: "Сумма кредита",
			Min:         float64Ptr(0),
		},
		{
			Name:        "rate",
			Type:        "number",
			Required:    true,
			Description: "Годовая процентная ставка (%)",
			Min:         float64Ptr(0),
			Max:         float64Ptr(100),
		},
		{
			Name:        "months",
			Type:        "number",
			Required:    true,
			Description: "Срок кредита (месяцев)",
			Min:         float64Ptr(1),
		},
		{
			Name:        "type",
			Type:        "string",
			Required:    false,
			Description: "Тип платежа: annuity (аннуитетный) или differentiated (дифференцированный)",
			Default:     "annuity",
			Options:     []string{"annuity", "differentiated"},
		},
	}
}

func (c *CreditCalculator) ValidateParams(params map[string]interface{}) error {
	// Проверяем обязательные параметры
	requiredParams := []string{"amount", "rate", "months"}
	for _, param := range requiredParams {
		if _, ok := params[param]; !ok {
			return fmt.Errorf("missing required parameter: %s", param)
		}
	}
	
	// Проверяем типы и диапазоны
	amount, ok := params["amount"].(float64)
	if !ok {
		return fmt.Errorf("amount must be a number")
	}
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}
	
	rate, ok := params["rate"].(float64)
	if !ok {
		return fmt.Errorf("rate must be a number")
	}
	if rate < 0 || rate > 100 {
		return fmt.Errorf("rate must be between 0 and 100")
	}
	
	months, ok := params["months"].(float64)
	if !ok {
		return fmt.Errorf("months must be a number")
	}
	if months < 1 {
		return fmt.Errorf("months must be at least 1")
	}
	
	// Проверяем тип платежа
	if paymentType, ok := params["type"].(string); ok {
		if paymentType != "annuity" && paymentType != "differentiated" {
			return fmt.Errorf("type must be 'annuity' or 'differentiated'")
		}
	}
	
	return nil
}

func (c *CreditCalculator) Calculate(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	amount := params["amount"].(float64)
	rate := params["rate"].(float64)
	months := int(params["months"].(float64))
	
	paymentType := "annuity"
	if t, ok := params["type"].(string); ok {
		paymentType = t
	}
	
	if paymentType == "annuity" {
		return c.calculateAnnuity(amount, rate, months), nil
	}
	return c.calculateDifferentiated(amount, rate, months), nil
}

// CreditResult результат расчета кредита
type CreditResult struct {
	Type             string          `json:"type"`
	Amount           float64         `json:"amount"`
	Rate             float64         `json:"rate"`
	Months           int             `json:"months"`
	MonthlyPayment   *float64        `json:"monthly_payment,omitempty"`   // Для аннуитета
	TotalPayment     float64         `json:"total_payment"`
	TotalInterest    float64         `json:"total_interest"`
	Overpayment      float64         `json:"overpayment"`
	OverpaymentPct   float64         `json:"overpayment_pct"`
	Schedule         []PaymentDetail `json:"schedule"`
}

// PaymentDetail детали платежа
type PaymentDetail struct {
	Month            int     `json:"month"`
	Payment          float64 `json:"payment"`
	Principal        float64 `json:"principal"`
	Interest         float64 `json:"interest"`
	RemainingBalance float64 `json:"remaining_balance"`
}

func (c *CreditCalculator) calculateAnnuity(amount, rate float64, months int) *CreditResult {
	monthlyRate := rate / 100 / 12
	
	// Формула аннуитетного платежа: A = P * (r * (1 + r)^n) / ((1 + r)^n - 1)
	monthlyPayment := amount * (monthlyRate * math.Pow(1+monthlyRate, float64(months))) / 
		(math.Pow(1+monthlyRate, float64(months)) - 1)
	
	schedule := make([]PaymentDetail, months)
	remainingBalance := amount
	totalPayment := 0.0
	totalInterest := 0.0
	
	for i := 0; i < months; i++ {
		interest := remainingBalance * monthlyRate
		principal := monthlyPayment - interest
		remainingBalance -= principal
		
		// Корректируем последний платеж из-за округления
		if i == months-1 {
			principal += remainingBalance
			monthlyPayment = principal + interest
			remainingBalance = 0
		}
		
		schedule[i] = PaymentDetail{
			Month:            i + 1,
			Payment:          roundTo(monthlyPayment, 2),
			Principal:        roundTo(principal, 2),
			Interest:         roundTo(interest, 2),
			RemainingBalance: roundTo(math.Max(0, remainingBalance), 2),
		}
		
		totalPayment += monthlyPayment
		totalInterest += interest
	}
	
	overpayment := totalPayment - amount
	
	return &CreditResult{
		Type:           "annuity",
		Amount:         amount,
		Rate:           rate,
		Months:         months,
		MonthlyPayment: float64Ptr(roundTo(monthlyPayment, 2)),
		TotalPayment:   roundTo(totalPayment, 2),
		TotalInterest:  roundTo(totalInterest, 2),
		Overpayment:    roundTo(overpayment, 2),
		OverpaymentPct: roundTo((overpayment/amount)*100, 2),
		Schedule:       schedule,
	}
}

func (c *CreditCalculator) calculateDifferentiated(amount, rate float64, months int) *CreditResult {
	monthlyRate := rate / 100 / 12
	principalPayment := amount / float64(months)
	
	schedule := make([]PaymentDetail, months)
	remainingBalance := amount
	totalPayment := 0.0
	totalInterest := 0.0
	
	for i := 0; i < months; i++ {
		interest := remainingBalance * monthlyRate
		payment := principalPayment + interest
		remainingBalance -= principalPayment
		
		schedule[i] = PaymentDetail{
			Month:            i + 1,
			Payment:          roundTo(payment, 2),
			Principal:        roundTo(principalPayment, 2),
			Interest:         roundTo(interest, 2),
			RemainingBalance: roundTo(math.Max(0, remainingBalance), 2),
		}
		
		totalPayment += payment
		totalInterest += interest
	}
	
	overpayment := totalPayment - amount
	
	return &CreditResult{
		Type:           "differentiated",
		Amount:         amount,
		Rate:           rate,
		Months:         months,
		TotalPayment:   roundTo(totalPayment, 2),
		TotalInterest:  roundTo(totalInterest, 2),
		Overpayment:    roundTo(overpayment, 2),
		OverpaymentPct: roundTo((overpayment/amount)*100, 2),
		Schedule:       schedule,
	}
}

// Helper functions

func float64Ptr(f float64) *float64 {
	return &f
}

func roundTo(value float64, decimals int) float64 {
	multiplier := math.Pow(10, float64(decimals))
	return math.Round(value*multiplier) / multiplier
}
