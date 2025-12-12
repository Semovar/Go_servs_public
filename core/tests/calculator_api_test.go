package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"core/internal/calculators"
	"core/internal/handlers"
	"core/internal/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestCalculatorAPI_ListCalculators(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	calcService := services.NewCalculatorService(logger)
	handler := handlers.NewCalculatorHandler(calcService, logger)

	// Create request
	req := httptest.NewRequest(http.MethodGet, "/calculators", nil)
	w := httptest.NewRecorder()

	// Execute
	handler.ListCalculators(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var calculators []calculators.CalculatorInfo
	err := json.NewDecoder(w.Body).Decode(&calculators)
	require.NoError(t, err)

	// Should have at least credit calculator
	assert.NotEmpty(t, calculators)
	
	// Find credit calculator
	var creditCalc *calculators.CalculatorInfo
	for i := range calculators {
		if calculators[i].Name == "credit" {
			creditCalc = &calculators[i]
			break
		}
	}
	require.NotNil(t, creditCalc, "Credit calculator should be in the list")

	// Verify credit calculator has required params
	assert.NotEmpty(t, creditCalc.Params)
	
	paramNames := make(map[string]bool)
	for _, param := range creditCalc.Params {
		paramNames[param.Name] = true
	}
	
	assert.True(t, paramNames["amount"], "Should have amount parameter")
	assert.True(t, paramNames["rate"], "Should have rate parameter")
	assert.True(t, paramNames["months"], "Should have months parameter")
	assert.True(t, paramNames["type"], "Should have type parameter")
}

func TestCalculatorAPI_CalculateCredit_Annuity(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	calcService := services.NewCalculatorService(logger)
	handler := handlers.NewCalculatorHandler(calcService, logger)

	// Create request body
	requestBody := map[string]interface{}{
		"amount": 1000000.0,
		"rate":   12.0,
		"months": 12.0,
		"type":   "annuity",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/calculators/credit", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Execute
	handler.Calculate(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var result calculators.CreditResult
	err := json.NewDecoder(w.Body).Decode(&result)
	require.NoError(t, err)

	// Verify result
	assert.Equal(t, "annuity", result.Type)
	assert.Equal(t, 1000000.0, result.Amount)
	assert.Equal(t, 12.0, result.Rate)
	assert.Equal(t, 12, result.Months)
	assert.NotNil(t, result.MonthlyPayment)
	assert.Greater(t, result.TotalPayment, result.Amount)
	assert.Greater(t, result.Overpayment, 0.0)
	assert.Len(t, result.Schedule, 12)
}

func TestCalculatorAPI_CalculateCredit_Differentiated(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	calcService := services.NewCalculatorService(logger)
	handler := handlers.NewCalculatorHandler(calcService, logger)

	// Create request body
	requestBody := map[string]interface{}{
		"amount": 500000.0,
		"rate":   10.0,
		"months": 24.0,
		"type":   "differentiated",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/calculators/credit", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Execute
	handler.Calculate(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var result calculators.CreditResult
	err := json.NewDecoder(w.Body).Decode(&result)
	require.NoError(t, err)

	// Verify result
	assert.Equal(t, "differentiated", result.Type)
	assert.Equal(t, 500000.0, result.Amount)
	assert.Nil(t, result.MonthlyPayment)
	assert.Len(t, result.Schedule, 24)

	// Verify payments are decreasing
	for i := 1; i < len(result.Schedule); i++ {
		assert.LessOrEqual(t, result.Schedule[i].Payment, result.Schedule[i-1].Payment,
			"Payments should be decreasing in differentiated type")
	}
}

func TestCalculatorAPI_CalculateCredit_InvalidParams(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	calcService := services.NewCalculatorService(logger)
	handler := handlers.NewCalculatorHandler(calcService, logger)

	tests := []struct {
		name        string
		requestBody map[string]interface{}
		wantCode    int
	}{
		{
			name: "missing amount",
			requestBody: map[string]interface{}{
				"rate":   12.0,
				"months": 12.0,
			},
			wantCode: http.StatusBadRequest,
		},
		{
			name: "negative amount",
			requestBody: map[string]interface{}{
				"amount": -1000.0,
				"rate":   12.0,
				"months": 12.0,
			},
			wantCode: http.StatusBadRequest,
		},
		{
			name: "invalid rate",
			requestBody: map[string]interface{}{
				"amount": 1000000.0,
				"rate":   150.0,
				"months": 12.0,
			},
			wantCode: http.StatusBadRequest,
		},
		{
			name: "zero months",
			requestBody: map[string]interface{}{
				"amount": 1000000.0,
				"rate":   12.0,
				"months": 0.0,
			},
			wantCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/calculators/credit", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.Calculate(w, req)

			assert.Equal(t, tt.wantCode, w.Code)
		})
	}
}

func TestCalculatorAPI_CalculateCredit_InvalidJSON(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	calcService := services.NewCalculatorService(logger)
	handler := handlers.NewCalculatorHandler(calcService, logger)

	req := httptest.NewRequest(http.MethodPost, "/calculators/credit", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Calculate(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCalculatorAPI_CalculateNonExistent(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	calcService := services.NewCalculatorService(logger)
	handler := handlers.NewCalculatorHandler(calcService, logger)

	requestBody := map[string]interface{}{
		"param": "value",
	}
	bodyBytes, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/calculators/nonexistent", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Calculate(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
