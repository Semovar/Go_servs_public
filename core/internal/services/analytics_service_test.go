package services

import (
	"context"
	"core/internal/models"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// MockAnalyticsRepository - мок для AnalyticsRepository
type MockAnalyticsRepository struct {
	mock.Mock
}

func (m *MockAnalyticsRepository) GetSummary(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) (*models.AnalyticsSummary, error) {
	args := m.Called(ctx, tenantID, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.AnalyticsSummary), args.Error(1)
}

func (m *MockAnalyticsRepository) GetCategoryAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.CategoryAggregation, error) {
	args := m.Called(ctx, tenantID, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.CategoryAggregation), args.Error(1)
}

func (m *MockAnalyticsRepository) GetMonthlyTrends(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.MonthlyTrend, error) {
	args := m.Called(ctx, tenantID, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.MonthlyTrend), args.Error(1)
}

func (m *MockAnalyticsRepository) GetTopCategories(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter, limit int, categoryType string) ([]*models.TopCategory, error) {
	args := m.Called(ctx, tenantID, filter, limit, categoryType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.TopCategory), args.Error(1)
}

func (m *MockAnalyticsRepository) GetAccountAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.AccountAggregation, error) {
	args := m.Called(ctx, tenantID, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.AccountAggregation), args.Error(1)
}

func (m *MockAnalyticsRepository) GetBankAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.BankAggregation, error) {
	args := m.Called(ctx, tenantID, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.BankAggregation), args.Error(1)
}

// Test Analytics Service
// Цель: Проверка аналитики по транзакциям (расходы/доходы/категории)

func TestAnalyticsService_GetSummary(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockAnalyticsRepository)
	service := NewAnalyticsService(mockRepo, logger)

	fromDate := time.Now().AddDate(0, -1, 0)
	toDate := time.Now()
	filter := models.AnalyticsFilter{
		From: &fromDate,
		To:   &toDate,
	}

	expectedSummary := &models.AnalyticsSummary{
		TotalIncome:  100000.0,
		TotalExpense: 50000.0,
		Balance:      50000.0,
	}

	mockRepo.On("GetSummary", ctx, tenantID, filter).Return(expectedSummary, nil)

	summary, err := service.GetSummary(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.Equal(t, expectedSummary.TotalIncome, summary.TotalIncome)
	assert.Equal(t, expectedSummary.TotalExpense, summary.TotalExpense)
	assert.Equal(t, expectedSummary.Balance, summary.Balance)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetSummary_WithAmountFilters(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockAnalyticsRepository)
	service := NewAnalyticsService(mockRepo, logger)

	fromDate := time.Now().AddDate(0, -1, 0)
	toDate := time.Now()
	minAmount := 1000.0
	maxAmount := 10000.0
	filter := models.AnalyticsFilter{
		From:      &fromDate,
		To:        &toDate,
		MinAmount: &minAmount,
		MaxAmount: &maxAmount,
	}

	expectedSummary := &models.AnalyticsSummary{
		TotalIncome:  50000.0,
		TotalExpense: 25000.0,
		Balance:      25000.0,
	}

	mockRepo.On("GetSummary", ctx, tenantID, filter).Return(expectedSummary, nil)

	summary, err := service.GetSummary(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.Equal(t, expectedSummary.TotalIncome, summary.TotalIncome)
	assert.Equal(t, expectedSummary.TotalExpense, summary.TotalExpense)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetCategoryAggregation(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockAnalyticsRepository)
	service := NewAnalyticsService(mockRepo, logger)

	fromDate := time.Now().AddDate(0, -1, 0)
	toDate := time.Now()
	filter := models.AnalyticsFilter{
		From: &fromDate,
		To:   &toDate,
	}

	expectedAggregation := []*models.CategoryAggregation{
		{
			CategoryID:   uuid.New(),
			CategoryName: "Food",
			Amount:       15000.0,
			Count:        10,
		},
		{
			CategoryID:   uuid.New(),
			CategoryName: "Transport",
			Amount:       5000.0,
			Count:        5,
		},
	}

	mockRepo.On("GetCategoryAggregation", ctx, tenantID, filter).Return(expectedAggregation, nil)

	aggregation, err := service.GetCategoryAggregation(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.Len(t, aggregation, 2)
	assert.Equal(t, expectedAggregation[0].CategoryName, aggregation[0].CategoryName)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetMonthlyTrends(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockAnalyticsRepository)
	service := NewAnalyticsService(mockRepo, logger)

	fromDate := time.Now().AddDate(0, -6, 0)
	toDate := time.Now()
	filter := models.AnalyticsFilter{
		From: &fromDate,
		To:   &toDate,
	}

	now := time.Now()
	expectedTrends := []*models.MonthlyTrend{
		{
			Year:    now.Year(),
			Month:   int(now.Month()),
			Income:  50000.0,
			Expense: 30000.0,
			Count:   15,
		},
		{
			Year:    now.AddDate(0, -1, 0).Year(),
			Month:   int(now.AddDate(0, -1, 0).Month()),
			Income:  45000.0,
			Expense: 25000.0,
			Count:   12,
		},
	}

	mockRepo.On("GetMonthlyTrends", ctx, tenantID, filter).Return(expectedTrends, nil)

	trends, err := service.GetMonthlyTrends(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.Len(t, trends, 2)
	
	// Verify trends are ordered by date DESC (newest first)
	if len(trends) > 1 {
		firstDate := time.Date(trends[0].Year, time.Month(trends[0].Month), 1, 0, 0, 0, 0, time.UTC)
		secondDate := time.Date(trends[1].Year, time.Month(trends[1].Month), 1, 0, 0, 0, 0, time.UTC)
		assert.True(t, firstDate.After(secondDate) || firstDate.Equal(secondDate))
	}
	
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetTopCategories(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockAnalyticsRepository)
	service := NewAnalyticsService(mockRepo, logger)

	fromDate := time.Now().AddDate(0, -1, 0)
	toDate := time.Now()
	filter := models.AnalyticsFilter{
		From: &fromDate,
		To:   &toDate,
	}

	expectedTopCategories := []*models.TopCategory{
		{
			CategoryID:   uuid.New(),
			CategoryName: "Food",
			Amount:       15000.0,
			Percentage:   30.0,
		},
		{
			CategoryID:   uuid.New(),
			CategoryName: "Transport",
			Amount:       10000.0,
			Percentage:   20.0,
		},
	}

	mockRepo.On("GetTopCategories", ctx, tenantID, filter, 5, "expense").Return(expectedTopCategories, nil)

	topCategories, err := service.GetTopCategories(ctx, tenantID, filter, 5, "expense")
	require.NoError(t, err)
	assert.Len(t, topCategories, 2)
	assert.LessOrEqual(t, len(topCategories), 5)
	
	// Verify ordering (highest amount first)
	if len(topCategories) > 1 {
		assert.GreaterOrEqual(t, topCategories[0].Amount, topCategories[1].Amount)
	}
	
	// Verify percentages sum to <= 100%
	totalPercentage := 0.0
	for _, cat := range topCategories {
		assert.Greater(t, cat.Percentage, 0.0)
		assert.LessOrEqual(t, cat.Percentage, 100.0)
		totalPercentage += cat.Percentage
	}
	assert.LessOrEqual(t, totalPercentage, 100.0)
	
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetAccountAggregation(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockAnalyticsRepository)
	service := NewAnalyticsService(mockRepo, logger)

	fromDate := time.Now().AddDate(0, -1, 0)
	toDate := time.Now()
	filter := models.AnalyticsFilter{
		From: &fromDate,
		To:   &toDate,
	}

	expectedAggregation := []*models.AccountAggregation{
		{
			AccountID:   uuid.New(),
			AccountName: "Main Account",
			Amount:      30000.0,
			Count:       15,
		},
		{
			AccountID:   uuid.New(),
			AccountName: "Savings Account",
			Amount:      20000.0,
			Count:       10,
		},
	}

	mockRepo.On("GetAccountAggregation", ctx, tenantID, filter).Return(expectedAggregation, nil)

	aggregation, err := service.GetAccountAggregation(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.Len(t, aggregation, 2)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetBankAggregation(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockAnalyticsRepository)
	service := NewAnalyticsService(mockRepo, logger)

	fromDate := time.Now().AddDate(0, -1, 0)
	toDate := time.Now()
	filter := models.AnalyticsFilter{
		From: &fromDate,
		To:   &toDate,
	}

	expectedAggregation := []*models.BankAggregation{
		{
			BankID:   uuid.New(),
			BankName: "Bank A",
			Amount:   40000.0,
			Count:    20,
		},
		{
			BankID:   uuid.New(),
			BankName: "Bank B",
			Amount:   10000.0,
			Count:    5,
		},
	}

	mockRepo.On("GetBankAggregation", ctx, tenantID, filter).Return(expectedAggregation, nil)

	aggregation, err := service.GetBankAggregation(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.Len(t, aggregation, 2)
	mockRepo.AssertExpectations(t)
}

// Helper functions (уже объявлены в investment_service_test.go)

