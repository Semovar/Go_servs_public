package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"core/internal/handlers"
	"core/internal/models"
	"core/internal/repository"
	"core/internal/services"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestAnalyticsAPI_GetMonthlyTrends(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test")
	}

	// Setup
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repos := repository.NewTestRepositories(db)
	logger, _ := zap.NewDevelopment()
	analyticsService := services.NewAnalyticsService(repos.Analytics, logger)
	handler := handlers.NewAnalyticsHandler(analyticsService, logger)

	ctx := context.Background()
	tenantID := uuid.New()

	// Create test data
	setupAnalyticsTestData(t, repos, tenantID)

	// Create request with tenant context
	req := httptest.NewRequest(http.MethodGet, "/analytics/trends", nil)
	req = req.WithContext(setTenantID(ctx, tenantID))
	w := httptest.NewRecorder()

	// Execute
	handler.GetMonthlyTrends(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var trends []models.MonthlyTrend
	err := json.NewDecoder(w.Body).Decode(&trends)
	require.NoError(t, err)
	assert.NotEmpty(t, trends)

	// Verify trends are ordered by date DESC
	for i := 1; i < len(trends); i++ {
		prev := trends[i-1]
		curr := trends[i]
		
		prevDate := time.Date(prev.Year, time.Month(prev.Month), 1, 0, 0, 0, 0, time.UTC)
		currDate := time.Date(curr.Year, time.Month(curr.Month), 1, 0, 0, 0, 0, time.UTC)
		
		assert.True(t, prevDate.After(currDate) || prevDate.Equal(currDate),
			"Trends should be ordered by date DESC")
	}

	// Verify each trend has valid data
	for _, trend := range trends {
		assert.Greater(t, trend.Year, 2000)
		assert.GreaterOrEqual(t, trend.Month, 1)
		assert.LessOrEqual(t, trend.Month, 12)
		assert.GreaterOrEqual(t, trend.Income, 0.0)
		assert.GreaterOrEqual(t, trend.Expense, 0.0)
		assert.GreaterOrEqual(t, trend.Count, 0)
	}
}

func TestAnalyticsAPI_GetMonthlyTrends_WithFilters(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test")
	}

	// Setup
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repos := repository.NewTestRepositories(db)
	logger, _ := zap.NewDevelopment()
	analyticsService := services.NewAnalyticsService(repos.Analytics, logger)
	handler := handlers.NewAnalyticsHandler(analyticsService, logger)

	ctx := context.Background()
	tenantID := uuid.New()

	// Create test data
	setupAnalyticsTestData(t, repos, tenantID)

	// Test with date filter
	now := time.Now()
	fromDate := now.AddDate(0, -1, 0).Format("2006-01-02")
	toDate := now.Format("2006-01-02")

	url := fmt.Sprintf("/analytics/trends?from=%s&to=%s", fromDate, toDate)
	req := httptest.NewRequest(http.MethodGet, url, nil)
	req = req.WithContext(setTenantID(ctx, tenantID))
	w := httptest.NewRecorder()

	handler.GetMonthlyTrends(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var trends []models.MonthlyTrend
	err := json.NewDecoder(w.Body).Decode(&trends)
	require.NoError(t, err)

	// All trends should be within the date range
	for _, trend := range trends {
		trendDate := time.Date(trend.Year, time.Month(trend.Month), 1, 0, 0, 0, 0, time.UTC)
		assert.True(t, trendDate.After(now.AddDate(0, -2, 0)) && trendDate.Before(now.AddDate(0, 1, 0)))
	}
}

func TestAnalyticsAPI_GetTopCategories(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test")
	}

	// Setup
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repos := repository.NewTestRepositories(db)
	logger, _ := zap.NewDevelopment()
	analyticsService := services.NewAnalyticsService(repos.Analytics, logger)
	handler := handlers.NewAnalyticsHandler(analyticsService, logger)

	ctx := context.Background()
	tenantID := uuid.New()

	// Create test data
	setupAnalyticsTestData(t, repos, tenantID)

	// Test expense categories
	req := httptest.NewRequest(http.MethodGet, "/analytics/top-categories?type=expense&limit=5", nil)
	req = req.WithContext(setTenantID(ctx, tenantID))
	w := httptest.NewRecorder()

	handler.GetTopCategories(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var topExpenses []models.TopCategory
	err := json.NewDecoder(w.Body).Decode(&topExpenses)
	require.NoError(t, err)
	assert.NotEmpty(t, topExpenses)
	assert.LessOrEqual(t, len(topExpenses), 5)

	// Verify ordering (highest amount first)
	for i := 1; i < len(topExpenses); i++ {
		assert.GreaterOrEqual(t, topExpenses[i-1].Amount, topExpenses[i].Amount,
			"Categories should be ordered by amount DESC")
	}

	// Verify percentages
	totalPercentage := 0.0
	for _, cat := range topExpenses {
		assert.Greater(t, cat.Amount, 0.0)
		assert.Greater(t, cat.Percentage, 0.0)
		assert.LessOrEqual(t, cat.Percentage, 100.0)
		totalPercentage += cat.Percentage
	}
	assert.LessOrEqual(t, totalPercentage, 100.0)

	// Test income categories
	req = httptest.NewRequest(http.MethodGet, "/analytics/top-categories?type=income&limit=3", nil)
	req = req.WithContext(setTenantID(ctx, tenantID))
	w = httptest.NewRecorder()

	handler.GetTopCategories(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var topIncome []models.TopCategory
	err = json.NewDecoder(w.Body).Decode(&topIncome)
	require.NoError(t, err)
	assert.LessOrEqual(t, len(topIncome), 3)
}

func TestAnalyticsAPI_GetTopCategories_WithAmountFilter(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test")
	}

	// Setup
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repos := repository.NewTestRepositories(db)
	logger, _ := zap.NewDevelopment()
	analyticsService := services.NewAnalyticsService(repos.Analytics, logger)
	handler := handlers.NewAnalyticsHandler(analyticsService, logger)

	ctx := context.Background()
	tenantID := uuid.New()

	// Create test data
	setupAnalyticsTestData(t, repos, tenantID)

	// Test with min amount filter
	req := httptest.NewRequest(http.MethodGet, "/analytics/top-categories?type=expense&limit=10&min_amount=10000", nil)
	req = req.WithContext(setTenantID(ctx, tenantID))
	w := httptest.NewRecorder()

	handler.GetTopCategories(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var topCategories []models.TopCategory
	err := json.NewDecoder(w.Body).Decode(&topCategories)
	require.NoError(t, err)

	// All categories should have amount >= 10000
	for _, cat := range topCategories {
		assert.GreaterOrEqual(t, cat.Amount, 10000.0)
	}
}

func TestAnalyticsAPI_GetSummary_WithAmountFilters(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test")
	}

	// Setup
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repos := repository.NewTestRepositories(db)
	logger, _ := zap.NewDevelopment()
	analyticsService := services.NewAnalyticsService(repos.Analytics, logger)
	handler := handlers.NewAnalyticsHandler(analyticsService, logger)

	ctx := context.Background()
	tenantID := uuid.New()

	// Create test data
	setupAnalyticsTestData(t, repos, tenantID)

	// Test with min amount
	req := httptest.NewRequest(http.MethodGet, "/analytics/summary?min_amount=5000", nil)
	req = req.WithContext(setTenantID(ctx, tenantID))
	w := httptest.NewRecorder()

	handler.GetSummary(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var summary1 models.AnalyticsSummary
	err := json.NewDecoder(w.Body).Decode(&summary1)
	require.NoError(t, err)

	// Test with max amount
	req = httptest.NewRequest(http.MethodGet, "/analytics/summary?max_amount=10000", nil)
	req = req.WithContext(setTenantID(ctx, tenantID))
	w = httptest.NewRecorder()

	handler.GetSummary(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var summary2 models.AnalyticsSummary
	err = json.NewDecoder(w.Body).Decode(&summary2)
	require.NoError(t, err)

	// Test with range
	req = httptest.NewRequest(http.MethodGet, "/analytics/summary?min_amount=5000&max_amount=15000", nil)
	req = req.WithContext(setTenantID(ctx, tenantID))
	w = httptest.NewRecorder()

	handler.GetSummary(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var summary3 models.AnalyticsSummary
	err = json.NewDecoder(w.Body).Decode(&summary3)
	require.NoError(t, err)

	// Summary with range should be <= sum of individual filters
	assert.LessOrEqual(t, summary3.TotalExpense, summary1.TotalExpense+summary2.TotalExpense)
}

// Helper functions

func setupAnalyticsTestData(t *testing.T, repos *repository.Repositories, tenantID uuid.UUID) {
	ctx := context.Background()
	now := time.Now()

	// Create categories
	categories := []*models.Category{
		{
			ID:       uuid.New(),
			TenantID: tenantID,
			Name:     "Food",
			Type:     "expense",
		},
		{
			ID:       uuid.New(),
			TenantID: tenantID,
			Name:     "Transport",
			Type:     "expense",
		},
		{
			ID:       uuid.New(),
			TenantID: tenantID,
			Name:     "Salary",
			Type:     "income",
		},
	}

	for _, cat := range categories {
		err := repos.Category.Create(ctx, cat)
		require.NoError(t, err)
	}

	// Create transactions
	transactions := []*models.Transaction{
		// Current month
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &categories[0].ID,
			Amount:          -15000,
			TransactionDate: now,
			Description:     "Groceries",
			Currency:        "RUB",
		},
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &categories[1].ID,
			Amount:          -5000,
			TransactionDate: now,
			Description:     "Gas",
			Currency:        "RUB",
		},
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &categories[2].ID,
			Amount:          50000,
			TransactionDate: now,
			Description:     "Salary",
			Currency:        "RUB",
		},
		// Previous month
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &categories[0].ID,
			Amount:          -12000,
			TransactionDate: now.AddDate(0, -1, 0),
			Description:     "Groceries",
			Currency:        "RUB",
		},
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &categories[2].ID,
			Amount:          45000,
			TransactionDate: now.AddDate(0, -1, 0),
			Description:     "Salary",
			Currency:        "RUB",
		},
	}

	for _, tx := range transactions {
		err := repos.Transaction.Create(ctx, tx)
		require.NoError(t, err)
	}
}

func setTenantID(ctx context.Context, tenantID uuid.UUID) context.Context {
	// This would normally use your middleware context key
	// For testing, we'll use a simple approach
	type contextKey string
	const tenantIDKey contextKey = "tenant_id"
	return context.WithValue(ctx, tenantIDKey, tenantID)
}

// setupTestDB создает подключение к тестовой БД и возвращает cleanup функцию
func setupTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	// Используем существующую БД из docker-compose
	// Можно переопределить через переменную окружения
	connStr := "postgres://budget_app:5326@localhost:5432/budget_saas?sslmode=disable"
	if envConnStr := os.Getenv("TEST_DATABASE_URL"); envConnStr != "" {
		connStr = envConnStr
	}
	
	db, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		t.Skipf("Skipping test: database not available: %v", err)
		return nil, func() {}
	}
	
	// Проверяем подключение с таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	err = db.Ping(ctx)
	if err != nil {
		db.Close()
		t.Skipf("Skipping test: database not available: %v", err)
		return nil, func() {}
	}
	
	cleanup := func() {
		db.Close()
	}
	
	return db, cleanup
}
