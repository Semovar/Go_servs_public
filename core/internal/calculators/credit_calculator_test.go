package calculators

import (
	"context"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreditCalculator_Name(t *testing.T) {
	calc := NewCreditCalculator()
	if calc.Name() != "credit" {
		t.Errorf("Expected name 'credit', got '%s'", calc.Name())
	}
}

func TestCreditCalculator_ValidateParams(t *testing.T) {
	calc := NewCreditCalculator()

	tests := []struct {
		name    string
		params  map[string]interface{}
		wantErr bool
	}{
		{
			name: "valid annuity params",
			params: map[string]interface{}{
				"amount": 1000000.0,
				"rate":   12.0,
				"months": 12.0,
				"type":   "annuity",
			},
			wantErr: false,
		},
		{
			name: "valid differentiated params",
			params: map[string]interface{}{
				"amount": 500000.0,
				"rate":   10.5,
				"months": 24.0,
				"type":   "differentiated",
			},
			wantErr: false,
		},
		{
			name: "missing amount",
			params: map[string]interface{}{
				"rate":   12.0,
				"months": 12.0,
			},
			wantErr: true,
		},
		{
			name: "negative amount",
			params: map[string]interface{}{
				"amount": -1000.0,
				"rate":   12.0,
				"months": 12.0,
			},
			wantErr: true,
		},
		{
			name: "invalid rate",
			params: map[string]interface{}{
				"amount": 1000000.0,
				"rate":   150.0,
				"months": 12.0,
			},
			wantErr: true,
		},
		{
			name: "zero months",
			params: map[string]interface{}{
				"amount": 1000000.0,
				"rate":   12.0,
				"months": 0.0,
			},
			wantErr: true,
		},
		{
			name: "invalid type",
			params: map[string]interface{}{
				"amount": 1000000.0,
				"rate":   12.0,
				"months": 12.0,
				"type":   "invalid",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := calc.ValidateParams(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateParams() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCreditCalculator_CalculateAnnuity(t *testing.T) {
	calc := NewCreditCalculator()
	ctx := context.Background()

	params := map[string]interface{}{
		"amount": 1000000.0,
		"rate":   12.0,
		"months": 12.0,
		"type":   "annuity",
	}

	result, err := calc.Calculate(ctx, params)
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}

	creditResult, ok := result.(*CreditResult)
	if !ok {
		t.Fatalf("Expected *CreditResult, got %T", result)
	}

	// Verify basic properties
	if creditResult.Type != "annuity" {
		t.Errorf("Expected type 'annuity', got '%s'", creditResult.Type)
	}

	if creditResult.Amount != 1000000.0 {
		t.Errorf("Expected amount 1000000, got %f", creditResult.Amount)
	}

	if creditResult.Rate != 12.0 {
		t.Errorf("Expected rate 12, got %f", creditResult.Rate)
	}

	if creditResult.Months != 12 {
		t.Errorf("Expected 12 months, got %d", creditResult.Months)
	}

	// Verify monthly payment exists
	if creditResult.MonthlyPayment == nil {
		t.Error("Expected monthly payment to be set for annuity")
	}

	// Verify total payment > amount (due to interest)
	if creditResult.TotalPayment <= creditResult.Amount {
		t.Errorf("Total payment (%f) should be greater than amount (%f)", 
			creditResult.TotalPayment, creditResult.Amount)
	}

	// Verify overpayment = total - amount
	expectedOverpayment := creditResult.TotalPayment - creditResult.Amount
	if !almostEqual(creditResult.Overpayment, expectedOverpayment, 0.01) {
		t.Errorf("Overpayment mismatch: got %f, want %f", 
			creditResult.Overpayment, expectedOverpayment)
	}

	// Verify schedule length
	if len(creditResult.Schedule) != 12 {
		t.Errorf("Expected 12 payment entries, got %d", len(creditResult.Schedule))
	}

	// Verify last payment has zero remaining balance
	lastPayment := creditResult.Schedule[len(creditResult.Schedule)-1]
	if lastPayment.RemainingBalance != 0 {
		t.Errorf("Expected final balance to be 0, got %f", lastPayment.RemainingBalance)
	}

	// Verify sum of all payments equals total payment (with tolerance for rounding)
	sumPayments := 0.0
	for _, p := range creditResult.Schedule {
		sumPayments += p.Payment
	}
	if !almostEqual(sumPayments, creditResult.TotalPayment, 0.1) {
		t.Errorf("Sum of payments (%f) doesn't match total payment (%f)", 
			sumPayments, creditResult.TotalPayment)
	}
}

func almostEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestCreditCalculator_CalculateDifferentiated(t *testing.T) {
	calc := NewCreditCalculator()
	ctx := context.Background()

	params := map[string]interface{}{
		"amount": 1000000.0,
		"rate":   12.0,
		"months": 12.0,
		"type":   "differentiated",
	}

	result, err := calc.Calculate(ctx, params)
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}

	creditResult, ok := result.(*CreditResult)
	if !ok {
		t.Fatalf("Expected *CreditResult, got %T", result)
	}

	// Verify type
	if creditResult.Type != "differentiated" {
		t.Errorf("Expected type 'differentiated', got '%s'", creditResult.Type)
	}

	// Verify monthly payment is nil for differentiated
	if creditResult.MonthlyPayment != nil {
		t.Error("Expected monthly payment to be nil for differentiated")
	}

	// Verify schedule length
	if len(creditResult.Schedule) != 12 {
		t.Errorf("Expected 12 payment entries, got %d", len(creditResult.Schedule))
	}

	// Verify payments are decreasing (characteristic of differentiated)
	for i := 1; i < len(creditResult.Schedule); i++ {
		if creditResult.Schedule[i].Payment > creditResult.Schedule[i-1].Payment {
			t.Errorf("Payment at month %d (%f) should be less than month %d (%f)",
				i+1, creditResult.Schedule[i].Payment,
				i, creditResult.Schedule[i-1].Payment)
		}
	}

	// Verify principal is constant
	expectedPrincipal := 1000000.0 / 12.0
	for i, p := range creditResult.Schedule {
		if roundTo(p.Principal, 2) != roundTo(expectedPrincipal, 2) {
			t.Errorf("Principal at month %d (%f) should be constant (%f)",
				i+1, p.Principal, expectedPrincipal)
		}
	}
}

func TestCreditCalculator_CompareTypes(t *testing.T) {
	calc := NewCreditCalculator()
	ctx := context.Background()

	baseParams := map[string]interface{}{
		"amount": 1000000.0,
		"rate":   12.0,
		"months": 12.0,
	}

	// Calculate annuity
	annuityParams := make(map[string]interface{})
	for k, v := range baseParams {
		annuityParams[k] = v
	}
	annuityParams["type"] = "annuity"

	annuityResult, err := calc.Calculate(ctx, annuityParams)
	if err != nil {
		t.Fatalf("Annuity calculation error: %v", err)
	}
	annuity := annuityResult.(*CreditResult)

	// Calculate differentiated
	diffParams := make(map[string]interface{})
	for k, v := range baseParams {
		diffParams[k] = v
	}
	diffParams["type"] = "differentiated"

	diffResult, err := calc.Calculate(ctx, diffParams)
	if err != nil {
		t.Fatalf("Differentiated calculation error: %v", err)
	}
	diff := diffResult.(*CreditResult)

	// Differentiated should have lower total payment than annuity
	if diff.TotalPayment >= annuity.TotalPayment {
		t.Errorf("Differentiated total (%f) should be less than annuity total (%f)",
			diff.TotalPayment, annuity.TotalPayment)
	}

	// Both should have same amount and rate
	if annuity.Amount != diff.Amount {
		t.Error("Amount should be the same for both types")
	}
	if annuity.Rate != diff.Rate {
		t.Error("Rate should be the same for both types")
	}
}

func TestCalculatorRegistry(t *testing.T) {
	registry := NewRegistry()

	// Test registration
	creditCalc := NewCreditCalculator()
	err := registry.Register(creditCalc)
	if err != nil {
		t.Fatalf("Failed to register calculator: %v", err)
	}

	// Test duplicate registration
	err = registry.Register(creditCalc)
	if err == nil {
		t.Error("Expected error when registering duplicate calculator")
	}

	// Test Get
	calc, err := registry.Get("credit")
	if err != nil {
		t.Fatalf("Failed to get calculator: %v", err)
	}
	if calc.Name() != "credit" {
		t.Errorf("Expected 'credit', got '%s'", calc.Name())
	}

	// Test Get non-existent
	_, err = registry.Get("nonexistent")
	if err == nil {
		t.Error("Expected error when getting non-existent calculator")
	}

	// Test List
	list := registry.List()
	if len(list) != 1 {
		t.Errorf("Expected 1 calculator, got %d", len(list))
	}
	if list[0].Name != "credit" {
		t.Errorf("Expected name 'credit', got '%s'", list[0].Name)
	}

	// Test Calculate through registry
	params := map[string]interface{}{
		"amount": 100000.0,
		"rate":   10.0,
		"months": 6.0,
		"type":   "annuity",
	}

	result, err := registry.Calculate(context.Background(), "credit", params)
	if err != nil {
		t.Fatalf("Calculate through registry failed: %v", err)
	}
	if result == nil {
		t.Error("Expected non-nil result")
	}
}

// Test граничных условий
// Цель: Проверка корректности формул на граничных значениях (0%, 100 лет, отрицательные, переплата)

func TestCreditCalculator_EdgeCases_ZeroRate(t *testing.T) {
	calc := NewCreditCalculator()
	ctx := context.Background()

	params := map[string]interface{}{
		"amount": 1000000.0,
		"rate":   0.0, // 0% ставка
		"months": 12.0,
		"type":   "annuity",
	}

	result, err := calc.Calculate(ctx, params)
	require.NoError(t, err)

	creditResult := result.(*CreditResult)
	// При 0% ставке переплата должна быть 0
	assert.Equal(t, 0.0, creditResult.Overpayment)
	// Общая сумма должна равняться сумме кредита
	assert.InDelta(t, creditResult.Amount, creditResult.TotalPayment, 0.01)
	// Ежемесячный платеж должен быть amount / months
	expectedMonthly := creditResult.Amount / float64(creditResult.Months)
	assert.InDelta(t, expectedMonthly, *creditResult.MonthlyPayment, 0.01)
}

func TestCreditCalculator_EdgeCases_VeryLongTerm(t *testing.T) {
	calc := NewCreditCalculator()
	ctx := context.Background()

	params := map[string]interface{}{
		"amount": 1000000.0,
		"rate":   5.0,
		"months": 1200.0, // 100 лет
		"type":   "annuity",
	}

	result, err := calc.Calculate(ctx, params)
	require.NoError(t, err)

	creditResult := result.(*CreditResult)
	// При очень длинном сроке переплата должна быть значительной
	assert.Greater(t, creditResult.Overpayment, creditResult.Amount)
	// Ежемесячный платеж должен быть очень маленьким
	assert.Less(t, *creditResult.MonthlyPayment, creditResult.Amount/100)
}

func TestCreditCalculator_EdgeCases_MinimumAmount(t *testing.T) {
	calc := NewCreditCalculator()
	ctx := context.Background()

	params := map[string]interface{}{
		"amount": 1.0, // Минимальная сумма
		"rate":   12.0,
		"months": 12.0,
		"type":   "annuity",
	}

	result, err := calc.Calculate(ctx, params)
	require.NoError(t, err)

	creditResult := result.(*CreditResult)
	// Должен корректно обработать минимальную сумму
	assert.Greater(t, creditResult.TotalPayment, creditResult.Amount)
	assert.NotNil(t, creditResult.MonthlyPayment)
}

func TestCreditCalculator_EdgeCases_OneMonth(t *testing.T) {
	calc := NewCreditCalculator()
	ctx := context.Background()

	params := map[string]interface{}{
		"amount": 100000.0,
		"rate":   12.0,
		"months": 1.0, // Один месяц
		"type":   "annuity",
	}

	result, err := calc.Calculate(ctx, params)
	require.NoError(t, err)

	creditResult := result.(*CreditResult)
	// Должен быть только один платеж
	assert.Len(t, creditResult.Schedule, 1)
	// Переплата должна быть минимальной (проценты за 1 месяц)
	expectedOverpayment := creditResult.Amount * (creditResult.Rate / 100.0 / 12.0)
	assert.InDelta(t, expectedOverpayment, creditResult.Overpayment, 1.0)
}

func TestCreditCalculator_EdgeCases_HighRate(t *testing.T) {
	calc := NewCreditCalculator()
	ctx := context.Background()

	params := map[string]interface{}{
		"amount": 100000.0,
		"rate":   50.0, // Высокая ставка (50%)
		"months": 12.0,
		"type":   "annuity",
	}

	result, err := calc.Calculate(ctx, params)
	require.NoError(t, err)

	creditResult := result.(*CreditResult)
	// При высокой ставке переплата должна быть значительной
	assert.Greater(t, creditResult.Overpayment, creditResult.Amount*0.3) // Более 30% переплата
	// Ежемесячный платеж должен быть большим
	assert.Greater(t, *creditResult.MonthlyPayment, creditResult.Amount/10)
}

func TestCreditCalculator_EdgeCases_Differentiated_DecreasingPayments(t *testing.T) {
	calc := NewCreditCalculator()
	ctx := context.Background()

	params := map[string]interface{}{
		"amount": 1000000.0,
		"rate":   12.0,
		"months": 12.0,
		"type":   "differentiated",
	}

	result, err := calc.Calculate(ctx, params)
	require.NoError(t, err)

	creditResult := result.(*CreditResult)
	// Проверяем, что платежи строго убывают
	for i := 1; i < len(creditResult.Schedule); i++ {
		assert.Greater(t, creditResult.Schedule[i-1].Payment, creditResult.Schedule[i].Payment,
			"Payments should be strictly decreasing")
	}
	
	// Первый платеж должен быть самым большим
	firstPayment := creditResult.Schedule[0].Payment
	lastPayment := creditResult.Schedule[len(creditResult.Schedule)-1].Payment
	assert.Greater(t, firstPayment, lastPayment)
}

func TestCreditCalculator_EdgeCases_Rounding(t *testing.T) {
	calc := NewCreditCalculator()
	ctx := context.Background()

	params := map[string]interface{}{
		"amount": 1000000.0,
		"rate":   12.0,
		"months": 12.0,
		"type":   "annuity",
	}

	result, err := calc.Calculate(ctx, params)
	require.NoError(t, err)

	creditResult := result.(*CreditResult)
	// Сумма всех платежей должна быть близка к TotalPayment (с учетом округления)
	sumPayments := 0.0
	for _, p := range creditResult.Schedule {
		sumPayments += p.Payment
	}
	// Допускаем погрешность в 1 рубль из-за округления
	assert.InDelta(t, creditResult.TotalPayment, sumPayments, 1.0)
	
	// Последний платеж должен обнулить остаток
	lastPayment := creditResult.Schedule[len(creditResult.Schedule)-1]
	assert.Equal(t, 0.0, lastPayment.RemainingBalance)
}