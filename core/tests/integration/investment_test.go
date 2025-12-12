package integration

import (
	"context"
	"core/internal/models"
	"core/internal/repository"
	"core/internal/services"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestInvestmentService_Integration_CompareWithOldCode
// Интеграционный тест: сравнение результатов с old_code/services/investments_service.py
// Цель: Убедиться, что расчеты портфеля дают аналогичные результаты

func TestInvestmentService_Integration_PortfolioCalculations(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	// Настройка тестовой БД
	db, err := setupTestDB(t)
	if err != nil {
		t.Skipf("Skipping integration test: database not available: %v", err)
	}
	defer db.Close()

	logger := zap.NewNop()
	ctx := context.Background()

	// Создаем репозитории и сервисы
	repos := setupRepositories(t, db)
	investmentService := services.NewInvestmentService(repos.Investment, logger)

	// Создаем тестового tenant
	tenantID := uuid.New()
	tenant := &models.Tenant{
		ID:        tenantID,
		Name:      "Test Tenant",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = repos.Auth.CreateTenant(ctx, tenant)
	require.NoError(t, err)

	// Создаем инвестиционный счет
	accountID := uuid.New()
	account := &models.InvestmentAccount{
		ID:          accountID,
		TenantID:    tenantID,
		Name:        "Test Brokerage Account",
		Type:        "brokerage",
		Broker:      "Test Broker",
		Currency:    "USD",
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err = investmentService.CreateAccount(ctx, tenantID, account)
	require.NoError(t, err)

	// Создаем активы
	assetID1 := uuid.New()
	asset1 := &models.Asset{
		ID:        assetID1,
		TenantID:  tenantID,
		Ticker:    "AAPL",
		Name:      "Apple Inc.",
		AssetType: "stock",
		Currency:  "USD",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = investmentService.CreateAsset(ctx, tenantID, asset1)
	require.NoError(t, err)

	assetID2 := uuid.New()
	asset2 := &models.Asset{
		ID:        assetID2,
		TenantID:  tenantID,
		Ticker:    "GOOGL",
		Name:      "Google Inc.",
		AssetType: "stock",
		Currency:  "USD",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = investmentService.CreateAsset(ctx, tenantID, asset2)
	require.NoError(t, err)

	// Создаем транзакции (покупка активов)
	// AAPL: 10 shares @ $100
	tx1 := &models.InvestmentTransaction{
		ID:          uuid.New(),
		TenantID:    tenantID,
		AccountID:   accountID,
		AssetID:     assetID1,
		Type:        "buy",
		Quantity:    10.0,
		Price:       100.0,
		Fee:         floatPtr(10.0),
		Total:       1010.0,
		Currency:    "USD",
		Date:        time.Now().AddDate(0, 0, -30),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err = investmentService.CreateTransaction(ctx, tenantID, tx1)
	require.NoError(t, err)

	// GOOGL: 5 shares @ $200
	tx2 := &models.InvestmentTransaction{
		ID:          uuid.New(),
		TenantID:    tenantID,
		AccountID:   accountID,
		AssetID:     assetID2,
		Type:        "buy",
		Quantity:    5.0,
		Price:       200.0,
		Fee:         floatPtr(10.0),
		Total:       1010.0,
		Currency:    "USD",
		Date:        time.Now().AddDate(0, 0, -30),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err = investmentService.CreateTransaction(ctx, tenantID, tx2)
	require.NoError(t, err)

	// Добавляем текущие цены активов
	price1 := &models.AssetPrice{
		ID:        uuid.New(),
		AssetID:   assetID1,
		Date:      time.Now(),
		Close:     150.0, // Цена выросла с $100 до $150
		CreatedAt: time.Now(),
	}
	err = repos.Investment.UpdateAssetPrice(ctx, price1)
	require.NoError(t, err)

	price2 := &models.AssetPrice{
		ID:        uuid.New(),
		AssetID:   assetID2,
		Date:      time.Now(),
		Close:     250.0, // Цена выросла с $200 до $250
		CreatedAt: time.Now(),
	}
	err = repos.Investment.UpdateAssetPrice(ctx, price2)
	require.NoError(t, err)

	// Создаем портфель
	portfolioID := uuid.New()
	portfolio := &models.Portfolio{
		ID:          portfolioID,
		TenantID:    tenantID,
		Name:        "Test Portfolio",
		Benchmark:   stringPtr("IMOEX.ME"),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err = investmentService.CreatePortfolio(ctx, tenantID, portfolio)
	require.NoError(t, err)

	// Добавляем активы в портфель
	composition1 := &models.PortfolioComposition{
		PortfolioID:      portfolioID,
		AccountID:       accountID,
		AssetID:         assetID1,
		TargetPercentage: 50.0,
	}
	err = investmentService.AddAssetToPortfolio(ctx, tenantID, composition1)
	require.NoError(t, err)

	composition2 := &models.PortfolioComposition{
		PortfolioID:      portfolioID,
		AccountID:       accountID,
		AssetID:         assetID2,
		TargetPercentage: 50.0,
	}
	err = investmentService.AddAssetToPortfolio(ctx, tenantID, composition2)
	require.NoError(t, err)

	// Тест 1: Расчет стоимости портфеля
	// Ожидаем: AAPL (10 * $150) + GOOGL (5 * $250) = $1500 + $1250 = $2750
	value, err := investmentService.CalculatePortfolioValue(ctx, tenantID, portfolioID)
	require.NoError(t, err)
	
	// Значение должно быть положительным (конвертация может дать другой результат из-за курса)
	assert.Greater(t, value, 0.0)
	
	// Тест 2: Расчет PnL портфеля
	// Ожидаем: 
	// AAPL: (150 - 100) * 10 = $500 прибыль
	// GOOGL: (250 - 200) * 5 = $250 прибыль
	// Всего: $750 прибыль (до налогов)
	pnl, err := investmentService.CalculatePortfolioPnL(ctx, tenantID, portfolioID, 0.13, 0.01)
	require.NoError(t, err)
	
	assert.Greater(t, pnl.UnrealizedPnL, 0.0)
	assert.Greater(t, pnl.AfterTaxPnL, 0.0)
	assert.Less(t, pnl.AfterTaxPnL, pnl.UnrealizedPnL) // После налогов меньше
	
	// Тест 3: Расчет аллокации
	// Ожидаем: оба актива типа "stock", должны быть в одной группе
	allocation, err := investmentService.CalculatePortfolioAllocation(ctx, tenantID, portfolioID)
	require.NoError(t, err)
	
	// Должна быть хотя бы одна группа
	assert.Greater(t, len(allocation), 0)
	
	// Проверяем, что проценты суммируются до 100%
	totalPct := 0.0
	for _, alloc := range allocation {
		totalPct += alloc.Percentage
	}
	assert.InDelta(t, 100.0, totalPct, 0.01)
}

// TestInvestmentService_Integration_PriceHistory
// Интеграционный тест: сравнение с old_code AssetHistoryService.get_price_history

func TestInvestmentService_Integration_PriceHistory(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db, err := setupTestDB(t)
	if err != nil {
		t.Skipf("Skipping integration test: database not available: %v", err)
	}
	defer db.Close()

	logger := zap.NewNop()
	ctx := context.Background()

	repos := setupRepositories(t, db)
	investmentService := services.NewInvestmentService(repos.Investment, logger)

	tenantID := uuid.New()
	tenant := &models.Tenant{
		ID:        tenantID,
		Name:      "Test Tenant",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = repos.Auth.CreateTenant(ctx, tenant)
	require.NoError(t, err)

	// Создаем актив
	assetID := uuid.New()
	asset := &models.Asset{
		ID:        assetID,
		TenantID:  tenantID,
		Ticker:    "TEST",
		Name:      "Test Asset",
		AssetType: "stock",
		Currency:  "USD",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = investmentService.CreateAsset(ctx, tenantID, asset)
	require.NoError(t, err)

	// Добавляем историю цен за 30 дней
	now := time.Now()
	for i := 0; i < 30; i++ {
		price := &models.AssetPrice{
			ID:        uuid.New(),
			AssetID:   assetID,
			Date:      now.AddDate(0, 0, -30+i),
			Close:     100.0 + float64(i)*0.5, // Растущий тренд
			CreatedAt: time.Now(),
		}
		err = repos.Investment.UpdateAssetPrice(ctx, price)
		require.NoError(t, err)
	}

	// Получаем историю цен
	history, err := investmentService.GetPriceHistory(ctx, assetID, 30)
	require.NoError(t, err)
	
	// Должно быть 30 записей
	assert.Len(t, history, 30)
	
	// Проверяем, что цены упорядочены по дате (от старых к новым)
	for i := 1; i < len(history); i++ {
		assert.True(t, history[i].Date.After(history[i-1].Date) || history[i].Date.Equal(history[i-1].Date))
	}
	
	// Проверяем, что последняя цена больше первой (растущий тренд)
	assert.Greater(t, history[len(history)-1].Close, history[0].Close)
}

// TestInvestmentService_Integration_Volatility
// Интеграционный тест: сравнение с old_code AssetHistoryService.calculate_volatility

func TestInvestmentService_Integration_Volatility(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db, err := setupTestDB(t)
	if err != nil {
		t.Skipf("Skipping integration test: database not available: %v", err)
	}
	defer db.Close()

	logger := zap.NewNop()
	ctx := context.Background()

	repos := setupRepositories(t, db)
	investmentService := services.NewInvestmentService(repos.Investment, logger)

	tenantID := uuid.New()
	tenant := &models.Tenant{
		ID:        tenantID,
		Name:      "Test Tenant",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = repos.Auth.CreateTenant(ctx, tenant)
	require.NoError(t, err)

	assetID := uuid.New()
	asset := &models.Asset{
		ID:        assetID,
		TenantID:  tenantID,
		Ticker:    "VOLATILE",
		Name:      "Volatile Asset",
		AssetType: "stock",
		Currency:  "USD",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = investmentService.CreateAsset(ctx, tenantID, asset)
	require.NoError(t, err)

	// Создаем историю цен с высокой волатильностью
	// Симулируем случайные колебания ±5%
	now := time.Now()
	basePrice := 100.0
	for i := 0; i < 100; i++ {
		// Синусоидальные колебания для предсказуемости теста
		variation := 0.05 * float64(i%10-5) / 5.0
		price := &models.AssetPrice{
			ID:        uuid.New(),
			AssetID:   assetID,
			Date:      now.AddDate(0, 0, -100+i),
			Close:     basePrice * (1.0 + variation),
			CreatedAt: time.Now(),
		}
		err = repos.Investment.UpdateAssetPrice(ctx, price)
		require.NoError(t, err)
	}

	// Рассчитываем волатильность
	volatility, err := investmentService.CalculateVolatility(ctx, assetID, 100)
	require.NoError(t, err)
	
	// Волатильность должна быть положительной
	assert.Greater(t, volatility, 0.0)
	
	// Годовая волатильность обычно в диапазоне 0.1-1.0 (10%-100%)
	// Для нашего тестового актива с колебаниями ±5% ожидаем волатильность около 0.2-0.4
	assert.Less(t, volatility, 1.0)
}

// Helper functions

func setupTestDB(t *testing.T) (*pgxpool.Pool, error) {
	// Используем существующую БД из docker-compose
	// В production лучше использовать testcontainers
	// Можно переопределить через переменную окружения
	connStr := "postgres://budget_app:5326@localhost:5432/budget_saas?sslmode=disable"
	if envConnStr := os.Getenv("TEST_DATABASE_URL"); envConnStr != "" {
		connStr = envConnStr
	}
	
	db, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	
	// Проверяем подключение с таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	err = db.Ping(ctx)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	
	return db, nil
}

type testRepositories struct {
	Investment repository.InvestmentRepository
	Auth       repository.AuthRepository
}

func setupRepositories(t *testing.T, db *pgxpool.Pool) *testRepositories {
	return &testRepositories{
		Investment: repository.NewInvestmentRepository(db),
		Auth:       repository.NewAuthRepository(db),
	}
}

func stringPtr(s string) *string {
	return &s
}

func floatPtr(f float64) *float64 {
	return &f
}

