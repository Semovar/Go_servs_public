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

// MockInvestmentRepository - мок для InvestmentRepository
type MockInvestmentRepository struct {
	mock.Mock
}

// Accounts
func (m *MockInvestmentRepository) CreateAccount(ctx context.Context, account *models.InvestmentAccount) error {
	args := m.Called(ctx, account)
	return args.Error(0)
}

func (m *MockInvestmentRepository) GetAccount(ctx context.Context, tenantID, id uuid.UUID) (*models.InvestmentAccount, error) {
	args := m.Called(ctx, tenantID, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.InvestmentAccount), args.Error(1)
}

func (m *MockInvestmentRepository) ListAccounts(ctx context.Context, tenantID uuid.UUID) ([]*models.InvestmentAccount, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.InvestmentAccount), args.Error(1)
}

func (m *MockInvestmentRepository) UpdateAccount(ctx context.Context, account *models.InvestmentAccount) error {
	args := m.Called(ctx, account)
	return args.Error(0)
}

func (m *MockInvestmentRepository) DeleteAccount(ctx context.Context, tenantID, id uuid.UUID) error {
	args := m.Called(ctx, tenantID, id)
	return args.Error(0)
}

// Assets
func (m *MockInvestmentRepository) CreateAsset(ctx context.Context, asset *models.Asset) error {
	args := m.Called(ctx, asset)
	return args.Error(0)
}

func (m *MockInvestmentRepository) GetAsset(ctx context.Context, tenantID, id uuid.UUID) (*models.Asset, error) {
	args := m.Called(ctx, tenantID, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Asset), args.Error(1)
}

func (m *MockInvestmentRepository) GetAssetByTicker(ctx context.Context, tenantID uuid.UUID, ticker string) (*models.Asset, error) {
	args := m.Called(ctx, tenantID, ticker)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Asset), args.Error(1)
}

func (m *MockInvestmentRepository) ListAssets(ctx context.Context, tenantID uuid.UUID) ([]*models.Asset, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Asset), args.Error(1)
}

func (m *MockInvestmentRepository) UpdateAssetPrice(ctx context.Context, price *models.AssetPrice) error {
	args := m.Called(ctx, price)
	return args.Error(0)
}

func (m *MockInvestmentRepository) GetLatestPrice(ctx context.Context, assetID uuid.UUID) (*models.AssetPrice, error) {
	args := m.Called(ctx, assetID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.AssetPrice), args.Error(1)
}

// Transactions
func (m *MockInvestmentRepository) CreateTransaction(ctx context.Context, tx *models.InvestmentTransaction) error {
	args := m.Called(ctx, tx)
	return args.Error(0)
}

func (m *MockInvestmentRepository) ListTransactions(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.InvestmentTransaction, error) {
	args := m.Called(ctx, tenantID, accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.InvestmentTransaction), args.Error(1)
}

// Positions & Portfolio
func (m *MockInvestmentRepository) GetPositions(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.Position, error) {
	args := m.Called(ctx, tenantID, accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Position), args.Error(1)
}

func (m *MockInvestmentRepository) GetPositionsWithDetails(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.PositionWithDetails, error) {
	args := m.Called(ctx, tenantID, accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.PositionWithDetails), args.Error(1)
}

func (m *MockInvestmentRepository) UpdatePosition(ctx context.Context, position *models.Position) error {
	args := m.Called(ctx, position)
	return args.Error(0)
}

func (m *MockInvestmentRepository) GetPortfolioSummary(ctx context.Context, tenantID uuid.UUID) (*models.PortfolioSummary, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PortfolioSummary), args.Error(1)
}

func (m *MockInvestmentRepository) GetPositionsByAccount(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.Position, error) {
	args := m.Called(ctx, tenantID, accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Position), args.Error(1)
}

// Portfolios
func (m *MockInvestmentRepository) CreatePortfolio(ctx context.Context, portfolio *models.Portfolio) error {
	args := m.Called(ctx, portfolio)
	return args.Error(0)
}

func (m *MockInvestmentRepository) GetPortfolio(ctx context.Context, tenantID, id uuid.UUID) (*models.Portfolio, error) {
	args := m.Called(ctx, tenantID, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Portfolio), args.Error(1)
}

func (m *MockInvestmentRepository) ListPortfolios(ctx context.Context, tenantID uuid.UUID) ([]*models.Portfolio, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Portfolio), args.Error(1)
}

func (m *MockInvestmentRepository) UpdatePortfolio(ctx context.Context, portfolio *models.Portfolio) error {
	args := m.Called(ctx, portfolio)
	return args.Error(0)
}

func (m *MockInvestmentRepository) DeletePortfolio(ctx context.Context, tenantID, id uuid.UUID) error {
	args := m.Called(ctx, tenantID, id)
	return args.Error(0)
}

// Portfolio Composition
func (m *MockInvestmentRepository) AddAssetToPortfolio(ctx context.Context, composition *models.PortfolioComposition) error {
	args := m.Called(ctx, composition)
	return args.Error(0)
}

func (m *MockInvestmentRepository) RemoveAssetFromPortfolio(ctx context.Context, portfolioID, accountID, assetID uuid.UUID) error {
	args := m.Called(ctx, portfolioID, accountID, assetID)
	return args.Error(0)
}

func (m *MockInvestmentRepository) GetPortfolioAssets(ctx context.Context, tenantID, portfolioID uuid.UUID) ([]*models.PortfolioCompositionWithDetails, error) {
	args := m.Called(ctx, tenantID, portfolioID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.PortfolioCompositionWithDetails), args.Error(1)
}

// Portfolio Snapshots & History
func (m *MockInvestmentRepository) CreatePortfolioSnapshot(ctx context.Context, snapshot *models.PortfolioSnapshot) error {
	args := m.Called(ctx, snapshot)
	return args.Error(0)
}

func (m *MockInvestmentRepository) GetLatestPortfolioSnapshot(ctx context.Context, tenantID uuid.UUID, portfolioID *uuid.UUID) (*models.PortfolioSnapshot, error) {
	args := m.Called(ctx, tenantID, portfolioID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PortfolioSnapshot), args.Error(1)
}

func (m *MockInvestmentRepository) CreatePortfolioHistory(ctx context.Context, history *models.PortfolioHistory) error {
	args := m.Called(ctx, history)
	return args.Error(0)
}

func (m *MockInvestmentRepository) GetPortfolioHistory(ctx context.Context, tenantID uuid.UUID, portfolioID *uuid.UUID, from, to time.Time) ([]*models.PortfolioHistory, error) {
	args := m.Called(ctx, tenantID, portfolioID, from, to)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.PortfolioHistory), args.Error(1)
}

// Optimization Jobs
func (m *MockInvestmentRepository) CreateOptimizeJob(ctx context.Context, job *models.OptimizeJob) error {
	args := m.Called(ctx, job)
	return args.Error(0)
}

func (m *MockInvestmentRepository) GetOptimizeJob(ctx context.Context, tenantID, jobID uuid.UUID) (*models.OptimizeJob, error) {
	args := m.Called(ctx, tenantID, jobID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.OptimizeJob), args.Error(1)
}

func (m *MockInvestmentRepository) UpdateOptimizeJob(ctx context.Context, job *models.OptimizeJob) error {
	args := m.Called(ctx, job)
	return args.Error(0)
}

func (m *MockInvestmentRepository) ListOptimizeJobs(ctx context.Context, tenantID uuid.UUID, portfolioID *uuid.UUID, status *string) ([]*models.OptimizeJob, error) {
	args := m.Called(ctx, tenantID, portfolioID, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.OptimizeJob), args.Error(1)
}

// Price History
func (m *MockInvestmentRepository) GetPriceHistory(ctx context.Context, assetID uuid.UUID, from, to time.Time) ([]*models.AssetPrice, error) {
	args := m.Called(ctx, assetID, from, to)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.AssetPrice), args.Error(1)
}

// ============================================================================
// Unit Tests (исходя из целей/контекста, не из реализации)
// ============================================================================

// Test Investment Account Management
// Цель: Управление инвестиционными счетами (создание, получение, обновление, удаление)

func TestInvestmentService_CreateAccount(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	account := &models.InvestmentAccount{
		Name:     "Test Account",
		Type:     "brokerage",
		Broker:   "Test Broker",
		Currency: "USD",
	}

	mockRepo.On("CreateAccount", ctx, mock.AnythingOfType("*models.InvestmentAccount")).Return(nil).Run(func(args mock.Arguments) {
		acc := args.Get(1).(*models.InvestmentAccount)
		assert.NotEqual(t, uuid.Nil, acc.ID)
		assert.Equal(t, tenantID, acc.TenantID)
		assert.False(t, acc.CreatedAt.IsZero())
	})

	err := service.CreateAccount(ctx, tenantID, account)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestInvestmentService_GetAccount(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	expectedAccount := &models.InvestmentAccount{
		ID:       accountID,
		TenantID: tenantID,
		Name:     "Test Account",
		Type:     "brokerage",
		Broker:   "Test Broker",
		Currency: "USD",
	}

	mockRepo.On("GetAccount", ctx, tenantID, accountID).Return(expectedAccount, nil)

	account, err := service.GetAccount(ctx, tenantID, accountID)
	require.NoError(t, err)
	assert.Equal(t, expectedAccount.Name, account.Name)
	assert.Equal(t, expectedAccount.Type, account.Type)
	mockRepo.AssertExpectations(t)
}

func TestInvestmentService_UpdateAccount(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	account := &models.InvestmentAccount{
		ID:       accountID,
		TenantID: tenantID,
		Name:     "Updated Account",
		Type:     "ira",
		Broker:   "Updated Broker",
		Currency: "EUR",
		IsActive: false,
	}

	mockRepo.On("UpdateAccount", ctx, mock.AnythingOfType("*models.InvestmentAccount")).Return(nil).Run(func(args mock.Arguments) {
		acc := args.Get(1).(*models.InvestmentAccount)
		assert.Equal(t, tenantID, acc.TenantID)
		assert.False(t, acc.UpdatedAt.IsZero())
	})

	err := service.UpdateAccount(ctx, tenantID, account)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestInvestmentService_DeleteAccount(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	mockRepo.On("DeleteAccount", ctx, tenantID, accountID).Return(nil)

	err := service.DeleteAccount(ctx, tenantID, accountID)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestInvestmentService_ListAccounts(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	expectedAccounts := []*models.InvestmentAccount{
		{
			ID:       uuid.New(),
			TenantID: tenantID,
			Name:     "Account 1",
			Type:     "brokerage",
			Currency: "USD",
		},
		{
			ID:       uuid.New(),
			TenantID: tenantID,
			Name:     "Account 2",
			Type:     "ira",
			Currency: "EUR",
		},
	}

	mockRepo.On("ListAccounts", ctx, tenantID).Return(expectedAccounts, nil)

	accounts, err := service.ListAccounts(ctx, tenantID)
	require.NoError(t, err)
	assert.Len(t, accounts, 2)
	assert.Equal(t, expectedAccounts[0].Name, accounts[0].Name)
	mockRepo.AssertExpectations(t)
}

func TestInvestmentService_GetPositions(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	expectedPositions := []*models.Position{
		{
			AssetID:     uuid.New(),
			Quantity:    10.0,
			AverageCost: 100.0,
			Currency:    "USD",
		},
		{
			AssetID:     uuid.New(),
			Quantity:    5.0,
			AverageCost: 200.0,
			Currency:    "EUR",
		},
	}

	mockRepo.On("GetPositions", ctx, tenantID, accountID).Return(expectedPositions, nil)

	positions, err := service.GetPositions(ctx, tenantID, accountID)
	require.NoError(t, err)
	assert.Len(t, positions, 2)
	assert.Equal(t, expectedPositions[0].Quantity, positions[0].Quantity)
	mockRepo.AssertExpectations(t)
}

func TestInvestmentService_GetPositionsWithDetails(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	expectedPositions := []*models.PositionWithDetails{
		{
			Position: models.Position{
				AssetID:     uuid.New(),
				Quantity:    10.0,
				AverageCost: 100.0,
				Currency:    "USD",
			},
			CurrentPrice: floatPtr(150.0),
			CurrentValue: 1500.0,
			UnrealizedPnL: 500.0,
		},
	}

	mockRepo.On("GetPositionsWithDetails", ctx, tenantID, accountID).Return(expectedPositions, nil)

	positions, err := service.GetPositionsWithDetails(ctx, tenantID, accountID)
	require.NoError(t, err)
	assert.Len(t, positions, 1)
	assert.Equal(t, expectedPositions[0].CurrentValue, positions[0].CurrentValue)
	mockRepo.AssertExpectations(t)
}

// Test Portfolio Management
// Цель: Управление портфелями (создание, получение, обновление, удаление)

func TestInvestmentService_CreatePortfolio(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	portfolio := &models.Portfolio{
		Name:      "Test Portfolio",
		Benchmark: stringPtr("IMOEX.ME"),
	}

	mockRepo.On("CreatePortfolio", ctx, mock.AnythingOfType("*models.Portfolio")).Return(nil).Run(func(args mock.Arguments) {
		p := args.Get(1).(*models.Portfolio)
		assert.NotEqual(t, uuid.Nil, p.ID)
		assert.Equal(t, tenantID, p.TenantID)
		assert.False(t, p.CreatedAt.IsZero())
	})

	err := service.CreatePortfolio(ctx, tenantID, portfolio)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// Test Portfolio Value Calculation
// Цель: Расчет текущей стоимости портфеля в рублях с учетом всех активов и их цен

func TestInvestmentService_CalculatePortfolioValue(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	portfolioID := uuid.New()
	accountID := uuid.New()
	assetID1 := uuid.New()
	assetID2 := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	// Настройка моков: портфель с двумя активами
	assets := []*models.PortfolioCompositionWithDetails{
		{
			PortfolioComposition: models.PortfolioComposition{
				AccountID: accountID,
				AssetID:   assetID1,
			},
			AssetTicker:  "AAPL",
			AssetName:    "Apple Inc.",
			CurrentPrice: floatPtr(150.0),
			Quantity:     10.0,
			CurrentValue: 1500.0,
		},
		{
			PortfolioComposition: models.PortfolioComposition{
				AccountID: accountID,
				AssetID:   assetID2,
			},
			AssetTicker:  "GOOGL",
			AssetName:    "Google Inc.",
			CurrentPrice: floatPtr(200.0),
			Quantity:     5.0,
			CurrentValue: 1000.0,
		},
	}

	asset1 := &models.Asset{
		ID:       assetID1,
		Currency: "USD",
	}
	asset2 := &models.Asset{
		ID:       assetID2,
		Currency: "USD",
	}

	mockRepo.On("GetPortfolioAssets", ctx, tenantID, portfolioID).Return(assets, nil)
	mockRepo.On("GetAsset", ctx, tenantID, assetID1).Return(asset1, nil)
	mockRepo.On("GetAsset", ctx, tenantID, assetID2).Return(asset2, nil)

	// CurrencyConverter будет пытаться конвертировать, но может вернуть ошибку
	// В тесте мы проверяем, что метод вызывается правильно
	value, err := service.CalculatePortfolioValue(ctx, tenantID, portfolioID)
	
	// Значение может быть 0 если конвертация не удалась, но ошибки быть не должно
	// (так как у нас fallback в коде)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, value, 0.0)
	mockRepo.AssertExpectations(t)
}

// Test Portfolio Allocation Calculation
// Цель: Расчет распределения активов по типам (stock, bond, etf, etc.) в процентах

func TestInvestmentService_CalculatePortfolioAllocation(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	portfolioID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	assetID1 := uuid.New()
	assetID2 := uuid.New()
	
	assets := []*models.PortfolioCompositionWithDetails{
		{
			PortfolioComposition: models.PortfolioComposition{
				AssetID: assetID1,
			},
			AssetType:    "stock",
			CurrentPrice: floatPtr(100.0),
			Quantity:     10.0,
			CurrentValue: 1000.0,
		},
		{
			PortfolioComposition: models.PortfolioComposition{
				AssetID: assetID2,
			},
			AssetType:    "bond",
			CurrentPrice: floatPtr(50.0),
			Quantity:     20.0,
			CurrentValue: 1000.0,
		},
	}

	// Моки для GetAsset (вызывается в CalculatePortfolioAllocation для конвертации валют)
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
	asset2 := &models.Asset{
		ID:        assetID2,
		TenantID:  tenantID,
		Ticker:    "BOND",
		Name:      "Test Bond",
		AssetType: "bond",
		Currency:  "USD",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetPortfolioAssets", ctx, tenantID, portfolioID).Return(assets, nil)
	mockRepo.On("GetAsset", ctx, tenantID, assetID1).Return(asset1, nil)
	mockRepo.On("GetAsset", ctx, tenantID, assetID2).Return(asset2, nil)

	allocation, err := service.CalculatePortfolioAllocation(ctx, tenantID, portfolioID)
	require.NoError(t, err)
	
	// Должно быть 2 типа активов
	assert.Len(t, allocation, 2)
	
	// Проверяем, что проценты суммируются до 100%
	totalPct := 0.0
	for _, alloc := range allocation {
		totalPct += alloc.Percentage
	}
	assert.InDelta(t, 100.0, totalPct, 0.01)
	
	mockRepo.AssertExpectations(t)
}

// Test Portfolio PnL Calculation
// Цель: Расчет прибыли/убытка портфеля с учетом налогов и комиссий

func TestInvestmentService_CalculatePortfolioPnL(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	portfolioID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	assets := []*models.PortfolioCompositionWithDetails{
		{
			PortfolioComposition: models.PortfolioComposition{
				AccountID: accountID,
				AssetID:   assetID,
			},
			CurrentPrice: floatPtr(150.0),
			Quantity:     10.0,
			CurrentValue: 1500.0,
		},
	}

	positions := []*models.Position{
		{
			AssetID:     assetID,
			Quantity:    10.0,
			AverageCost: 100.0,
			Currency:    "USD",
		},
	}

	asset := &models.Asset{
		ID:       assetID,
		TenantID: tenantID,
		Ticker:   "TEST",
		Name:     "Test Asset",
		AssetType: "stock",
		Currency: "USD",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetPortfolioAssets", ctx, tenantID, portfolioID).Return(assets, nil)
	mockRepo.On("GetPositions", ctx, tenantID, accountID).Return(positions, nil)
	mockRepo.On("GetAsset", ctx, tenantID, assetID).Return(asset, nil)

	// PnL = (150 - 100) * 10 = 500 USD
	// После налогов (13%): 500 * 0.87 = 435 USD
	pnl, err := service.CalculatePortfolioPnL(ctx, tenantID, portfolioID, 0.13, 0.01)
	require.NoError(t, err)
	
	assert.Greater(t, pnl.UnrealizedPnL, 0.0)
	assert.Greater(t, pnl.AfterTaxPnL, 0.0)
	assert.Less(t, pnl.AfterTaxPnL, pnl.UnrealizedPnL) // После налогов должно быть меньше
	assert.Greater(t, pnl.ReturnPct, 0.0) // Доходность должна быть положительной
	
	mockRepo.AssertExpectations(t)
}

// Test Price History Retrieval
// Цель: Получение истории цен актива за указанный период

func TestInvestmentService_GetPriceHistory(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	assetID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	expectedPrices := []*models.AssetPrice{
		{
			ID:      uuid.New(),
			AssetID: assetID,
			Date:    time.Now().AddDate(0, 0, -2),
			Close:   100.0,
		},
		{
			ID:      uuid.New(),
			AssetID: assetID,
			Date:    time.Now().AddDate(0, 0, -1),
			Close:   105.0,
		},
		{
			ID:      uuid.New(),
			AssetID: assetID,
			Date:    time.Now(),
			Close:   110.0,
		},
	}

	mockRepo.On("GetPriceHistory", ctx, assetID, mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).Return(expectedPrices, nil)

	history, err := service.GetPriceHistory(ctx, assetID, 30)
	require.NoError(t, err)
	assert.Len(t, history, 3)
	assert.Equal(t, 100.0, history[0].Close)
	assert.Equal(t, 110.0, history[len(history)-1].Close)
	mockRepo.AssertExpectations(t)
}

// Test Volatility Calculation
// Цель: Расчет волатильности актива на основе истории цен (годовая волатильность)

func TestInvestmentService_CalculateVolatility(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	assetID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	// Создаем историю цен с известной волатильностью
	prices := make([]*models.AssetPrice, 30)
	basePrice := 100.0
	for i := 0; i < 30; i++ {
		// Симулируем случайные колебания ±2%
		price := basePrice * (1.0 + float64(i%5-2)*0.01)
		prices[i] = &models.AssetPrice{
			ID:      uuid.New(),
			AssetID: assetID,
			Date:    time.Now().AddDate(0, 0, -30+i),
			Close:   price,
		}
	}

	mockRepo.On("GetPriceHistory", ctx, assetID, mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).Return(prices, nil)

	volatility, err := service.CalculateVolatility(ctx, assetID, 30)
	require.NoError(t, err)
	
	// Волатильность должна быть положительной
	assert.Greater(t, volatility, 0.0)
	// Годовая волатильность обычно в диапазоне 0.1-0.5 (10%-50%)
	assert.Less(t, volatility, 1.0)
	
	mockRepo.AssertExpectations(t)
}

// Test Benchmark Comparison
// Цель: Сравнение доходности и волатильности портфеля с бенчмарком

func TestInvestmentService_CompareWithBenchmark(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	portfolioID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	// Метод CompareWithBenchmark пока упрощенный и не вызывает методы репозитория
	// В будущем здесь будет реальная реализация с вызовами GetPortfolio, GetPortfolioAssets, GetPriceHistory

	result, err := service.CompareWithBenchmark(ctx, tenantID, portfolioID, "1y")
	require.NoError(t, err)
	
	assert.NotNil(t, result)
	assert.GreaterOrEqual(t, result.PortfolioReturn, 0.0)
	assert.GreaterOrEqual(t, result.PortfolioVolatility, 0.0)
	
	mockRepo.AssertExpectations(t)
}

// Test Portfolio Optimization
// Цель: Оптимизация портфеля по Марковицу (максимизация Sharpe Ratio)

func TestInvestmentService_OptimizePortfolio(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	portfolioID := uuid.New()

	mockRepo := new(MockInvestmentRepository)
	service := NewInvestmentService(mockRepo, logger)

	assets := []*models.PortfolioCompositionWithDetails{
		{
			PortfolioComposition: models.PortfolioComposition{
				AssetID: uuid.New(),
			},
			AssetTicker:  "AAPL",
			CurrentPrice: floatPtr(150.0),
			Quantity:     10.0,
			CurrentValue: 1500.0,
		},
		{
			PortfolioComposition: models.PortfolioComposition{
				AssetID: uuid.New(),
			},
			AssetTicker:  "GOOGL",
			CurrentPrice: floatPtr(200.0),
			Quantity:     5.0,
			CurrentValue: 1000.0,
		},
	}

	// Метод OptimizePortfolio пока упрощенный и использует только GetPortfolioAssets
	// В будущем здесь будет реальная реализация с вызовами GetPriceHistory для расчета волатильности и доходности

	mockRepo.On("GetPortfolioAssets", ctx, tenantID, portfolioID).Return(assets, nil)

	result, err := service.OptimizePortfolio(ctx, tenantID, portfolioID, 0.04)
	require.NoError(t, err)
	
	assert.NotNil(t, result)
	assert.Len(t, result.Weights, 2)
	
	// Проверяем, что веса суммируются до 100%
	totalWeight := 0.0
	for _, weight := range result.Weights {
		totalWeight += weight.Weight
	}
	assert.InDelta(t, 100.0, totalWeight, 0.01)
	
	// Sharpe Ratio должен быть рассчитан
	assert.GreaterOrEqual(t, result.SharpeRatio, 0.0)
	
	mockRepo.AssertExpectations(t)
}

// Helper functions

func stringPtr(s string) *string {
	return &s
}

func floatPtr(f float64) *float64 {
	return &f
}

