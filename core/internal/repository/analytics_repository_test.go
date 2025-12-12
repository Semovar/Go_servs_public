package repository

import (
	"context"
	"core/internal/models"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnalyticsRepository_GetMonthlyTrends(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	repos := &Repositories{
		Analytics: &analyticsRepo{db: db},
		Transaction: &transactionRepo{db: db},
		Category: &categoryRepo{db: db},
	}

	ctx := context.Background()
	tenantID := uuid.New()

	// Create test categories
	incomeCategory := &models.Category{
		ID:       uuid.New(),
		TenantID: tenantID,
		Name:     "Salary",
		Type:     "income",
	}
	expenseCategory := &models.Category{
		ID:       uuid.New(),
		TenantID: tenantID,
		Name:     "Food",
		Type:     "expense",
	}

	err := repos.Category.Create(ctx, incomeCategory)
	require.NoError(t, err)
	err = repos.Category.Create(ctx, expenseCategory)
	require.NoError(t, err)

	// Create test transactions across different months
	now := time.Now()
	transactions := []*models.Transaction{
		// Current month - income
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &incomeCategory.ID,
			Amount:          50000,
			TransactionDate: now,
			Description:     "Salary",
			Currency:        "RUB",
		},
		// Current month - expense
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &expenseCategory.ID,
			Amount:          -10000,
			TransactionDate: now,
			Description:     "Groceries",
			Currency:        "RUB",
		},
		// Previous month - income
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &incomeCategory.ID,
			Amount:          45000,
			TransactionDate: now.AddDate(0, -1, 0),
			Description:     "Salary",
			Currency:        "RUB",
		},
		// Previous month - expense
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &expenseCategory.ID,
			Amount:          -8000,
			TransactionDate: now.AddDate(0, -1, 0),
			Description:     "Groceries",
			Currency:        "RUB",
		},
	}

	for _, tx := range transactions {
		err := repos.Transaction.Create(ctx, tx)
		require.NoError(t, err)
	}

	// Test GetMonthlyTrends
	filter := models.AnalyticsFilter{}
	trends, err := repos.Analytics.GetMonthlyTrends(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.NotEmpty(t, trends)

	// Should have at least 2 months
	assert.GreaterOrEqual(t, len(trends), 2)

	// Verify current month data
	currentMonth := trends[0] // Ordered DESC
	assert.Equal(t, now.Year(), currentMonth.Year)
	assert.Equal(t, int(now.Month()), currentMonth.Month)
	assert.Equal(t, 50000.0, currentMonth.Income)
	assert.Equal(t, 10000.0, currentMonth.Expense)
	assert.Equal(t, 40000.0, currentMonth.Balance)
	assert.Equal(t, 2, currentMonth.Count)

	// Test with date filter
	fromDate := now.AddDate(0, -1, -1)
	toDate := now.AddDate(0, 0, 1)
	filter = models.AnalyticsFilter{
		From: &fromDate,
		To:   &toDate,
	}
	trends, err = repos.Analytics.GetMonthlyTrends(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.NotEmpty(t, trends)
}

func TestAnalyticsRepository_GetTopCategories(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	repos := &Repositories{
		Analytics: &analyticsRepo{db: db},
		Transaction: &transactionRepo{db: db},
		Category: &categoryRepo{db: db},
	}

	ctx := context.Background()
	tenantID := uuid.New()

	// Create test categories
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
			Name:     "Entertainment",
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

	// Create transactions with different amounts
	now := time.Now()
	transactions := []*models.Transaction{
		// Food - highest expense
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
			CategoryID:      &categories[0].ID,
			Amount:          -5000,
			TransactionDate: now,
			Description:     "Restaurant",
			Currency:        "RUB",
		},
		// Transport - second highest
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &categories[1].ID,
			Amount:          -8000,
			TransactionDate: now,
			Description:     "Gas",
			Currency:        "RUB",
		},
		// Entertainment - third
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &categories[2].ID,
			Amount:          -3000,
			TransactionDate: now,
			Description:     "Cinema",
			Currency:        "RUB",
		},
		// Salary - income
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &categories[3].ID,
			Amount:          50000,
			TransactionDate: now,
			Description:     "Salary",
			Currency:        "RUB",
		},
	}

	for _, tx := range transactions {
		err := repos.Transaction.Create(ctx, tx)
		require.NoError(t, err)
	}

	// Test GetTopCategories - expenses only
	filter := models.AnalyticsFilter{}
	topExpenses, err := repos.Analytics.GetTopCategories(ctx, tenantID, filter, 3, "expense")
	require.NoError(t, err)
	assert.Len(t, topExpenses, 3)

	// Verify ordering (highest first)
	assert.Equal(t, "Food", topExpenses[0].CategoryName)
	assert.Equal(t, 20000.0, topExpenses[0].Amount) // 15000 + 5000
	assert.Equal(t, 2, topExpenses[0].Count)

	assert.Equal(t, "Transport", topExpenses[1].CategoryName)
	assert.Equal(t, 8000.0, topExpenses[1].Amount)

	assert.Equal(t, "Entertainment", topExpenses[2].CategoryName)
	assert.Equal(t, 3000.0, topExpenses[2].Amount)

	// Verify percentages sum to 100
	totalPercentage := 0.0
	for _, cat := range topExpenses {
		totalPercentage += cat.Percentage
		assert.Greater(t, cat.Percentage, 0.0)
	}
	assert.InDelta(t, 100.0, totalPercentage, 0.01)

	// Test GetTopCategories - income only
	topIncome, err := repos.Analytics.GetTopCategories(ctx, tenantID, filter, 5, "income")
	require.NoError(t, err)
	assert.Len(t, topIncome, 1)
	assert.Equal(t, "Salary", topIncome[0].CategoryName)
	assert.Equal(t, 50000.0, topIncome[0].Amount)
	assert.Equal(t, 100.0, topIncome[0].Percentage)

	// Test with limit
	topExpenses2, err := repos.Analytics.GetTopCategories(ctx, tenantID, filter, 2, "expense")
	require.NoError(t, err)
	assert.Len(t, topExpenses2, 2)

	// Test with amount filter
	minAmount := 10000.0
	filter = models.AnalyticsFilter{
		MinAmount: &minAmount,
	}
	topExpenses3, err := repos.Analytics.GetTopCategories(ctx, tenantID, filter, 5, "expense")
	require.NoError(t, err)
	// Should only include Food category (total 20000)
	assert.Len(t, topExpenses3, 1)
	assert.Equal(t, "Food", topExpenses3[0].CategoryName)
}

func TestAnalyticsRepository_GetSummaryWithFilters(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	repos := &Repositories{
		Analytics: &analyticsRepo{db: db},
		Transaction: &transactionRepo{db: db},
		Category: &categoryRepo{db: db},
	}

	ctx := context.Background()
	tenantID := uuid.New()

	// Create test category
	category := &models.Category{
		ID:       uuid.New(),
		TenantID: tenantID,
		Name:     "Food",
		Type:     "expense",
	}
	err := repos.Category.Create(ctx, category)
	require.NoError(t, err)

	// Create transactions with different amounts
	now := time.Now()
	transactions := []*models.Transaction{
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &category.ID,
			Amount:          -5000,
			TransactionDate: now,
			Description:     "Small purchase",
			Currency:        "RUB",
		},
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &category.ID,
			Amount:          -15000,
			TransactionDate: now,
			Description:     "Large purchase",
			Currency:        "RUB",
		},
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			AccountID:       uuid.New(),
			CategoryID:      &category.ID,
			Amount:          -1000,
			TransactionDate: now,
			Description:     "Tiny purchase",
			Currency:        "RUB",
		},
	}

	for _, tx := range transactions {
		err := repos.Transaction.Create(ctx, tx)
		require.NoError(t, err)
	}

	// Test with min amount filter
	minAmount := 10000.0
	filter := models.AnalyticsFilter{
		MinAmount: &minAmount,
	}
	summary, err := repos.Analytics.GetSummary(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.Equal(t, 0.0, summary.TotalIncome)
	assert.Equal(t, 15000.0, summary.TotalExpense) // Only large purchase
	assert.Equal(t, -15000.0, summary.Balance)

	// Test with max amount filter
	maxAmount := 10000.0
	filter = models.AnalyticsFilter{
		MaxAmount: &maxAmount,
	}
	summary, err = repos.Analytics.GetSummary(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.Equal(t, 6000.0, summary.TotalExpense) // Small + Tiny

	// Test with range filter
	minAmount = 2000.0
	maxAmount = 10000.0
	filter = models.AnalyticsFilter{
		MinAmount: &minAmount,
		MaxAmount: &maxAmount,
	}
	summary, err = repos.Analytics.GetSummary(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.Equal(t, 5000.0, summary.TotalExpense) // Only small purchase
}
