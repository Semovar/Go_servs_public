package handlers

import (
	"core/internal/services"
	"encoding/json"
	"net/http"
	"go.uber.org/zap"
)

type Handlers struct {
	Transaction  *TransactionHandler
	Account      *AccountHandler
	Goal         *GoalHandler
	Bank         *BankHandler
	Category     *CategoryHandler
	Analytics    *AnalyticsHandler
	ML           *MLHandler
	Auth         *AuthHandler
	Calculator   *CalculatorHandler
	Investment   *InvestmentHandler
	ViewRefresh  *ViewRefreshHandler
}

func NewHandlers(
	transactionService *services.TransactionService,
	accountService *services.AccountService,
	goalService *services.GoalService,
	bankService *services.BankService,
	categoryService *services.CategoryService,
	analyticsService *services.AnalyticsService,
	authService *services.AuthService,
	calculatorService *services.CalculatorService,
	investmentService *services.InvestmentService,
	viewRefreshService *services.ViewRefreshService,
	logger *zap.Logger,
) *Handlers {
	return &Handlers{
		Transaction: NewTransactionHandler(transactionService, logger),
		Account:     NewAccountHandler(accountService, logger),
		Goal:        NewGoalHandler(goalService, logger),
		Bank:        NewBankHandler(bankService, logger),
		Category:    NewCategoryHandler(categoryService, logger),
		Analytics:   NewAnalyticsHandler(analyticsService, logger),
		ML:          NewMLHandler(transactionService, logger),
		Auth:        NewAuthHandler(authService, logger),
		Calculator:  NewCalculatorHandler(calculatorService, logger),
		Investment:  NewInvestmentHandler(investmentService),
		ViewRefresh: NewViewRefreshHandler(viewRefreshService),
	}
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	response := map[string]interface{}{
		"error":   message,
		"details": []string{},
	}
	if err != nil {
		response["message"] = err.Error()
	}
	json.NewEncoder(w).Encode(response)
}
