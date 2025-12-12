package services

import (
	"context"
	"core/internal/models"
	"core/internal/repository"
	"core/pkg/finance"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type InvestmentService struct {
	repo              repository.InvestmentRepository
	currencyConverter *finance.CurrencyConverter
	priceFetcher      *finance.PriceFetcher
	logger            *zap.Logger
}

func NewInvestmentService(repo repository.InvestmentRepository, logger *zap.Logger) *InvestmentService {
	return &InvestmentService{
		repo:              repo,
		currencyConverter: finance.NewCurrencyConverter(),
		priceFetcher:      finance.NewPriceFetcher(),
		logger:            logger,
	}
}

// Accounts

func (s *InvestmentService) CreateAccount(ctx context.Context, tenantID uuid.UUID, account *models.InvestmentAccount) error {
	account.ID = uuid.New()
	account.TenantID = tenantID
	account.CreatedAt = time.Now()
	account.UpdatedAt = time.Now()
	return s.repo.CreateAccount(ctx, account)
}

func (s *InvestmentService) GetAccount(ctx context.Context, tenantID, id uuid.UUID) (*models.InvestmentAccount, error) {
	return s.repo.GetAccount(ctx, tenantID, id)
}

func (s *InvestmentService) ListAccounts(ctx context.Context, tenantID uuid.UUID) ([]*models.InvestmentAccount, error) {
	return s.repo.ListAccounts(ctx, tenantID)
}

func (s *InvestmentService) UpdateAccount(ctx context.Context, tenantID uuid.UUID, account *models.InvestmentAccount) error {
	account.TenantID = tenantID
	account.UpdatedAt = time.Now()
	return s.repo.UpdateAccount(ctx, account)
}

func (s *InvestmentService) DeleteAccount(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.repo.DeleteAccount(ctx, tenantID, id)
}

// Assets

func (s *InvestmentService) CreateAsset(ctx context.Context, tenantID uuid.UUID, asset *models.Asset) error {
	asset.ID = uuid.New()
	asset.TenantID = tenantID
	asset.CreatedAt = time.Now()
	asset.UpdatedAt = time.Now()
	return s.repo.CreateAsset(ctx, asset)
}

func (s *InvestmentService) GetAsset(ctx context.Context, tenantID, id uuid.UUID) (*models.Asset, error) {
	return s.repo.GetAsset(ctx, tenantID, id)
}

func (s *InvestmentService) ListAssets(ctx context.Context, tenantID uuid.UUID) ([]*models.Asset, error) {
	return s.repo.ListAssets(ctx, tenantID)
}

func (s *InvestmentService) UpdateAssetPrice(ctx context.Context, price *models.AssetPrice) error {
	price.ID = uuid.New()
	price.CreatedAt = time.Now()
	return s.repo.UpdateAssetPrice(ctx, price)
}

// Transactions

func (s *InvestmentService) CreateTransaction(ctx context.Context, tenantID uuid.UUID, tx *models.InvestmentTransaction) error {
	tx.ID = uuid.New()
	tx.TenantID = tenantID
	tx.CreatedAt = time.Now()
	tx.UpdatedAt = time.Now()
	
	// Calculate total if not provided (or validate it)
	if tx.Total == 0 {
		tx.Total = tx.Quantity * tx.Price
		if tx.Fee != nil {
			tx.Total += *tx.Fee // Or subtract depending on type? Typically total is what you pay/receive
			// For buy: Total = (Qty * Price) + Fee
			// For sell: Total = (Qty * Price) - Fee
			// Let's assume Total is the net amount for now, or the user provides it explicitly
		}
	}

	return s.repo.CreateTransaction(ctx, tx)
}

func (s *InvestmentService) ListTransactions(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.InvestmentTransaction, error) {
	return s.repo.ListTransactions(ctx, tenantID, accountID)
}

// Portfolio

func (s *InvestmentService) GetPortfolioSummary(ctx context.Context, tenantID uuid.UUID) (*models.PortfolioSummary, error) {
	return s.repo.GetPortfolioSummary(ctx, tenantID)
}

func (s *InvestmentService) GetPositions(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.Position, error) {
	return s.repo.GetPositions(ctx, tenantID, accountID)
}

// CalculateAccountValue рассчитывает текущую стоимость всех активов на счёте в рублях
func (s *InvestmentService) CalculateAccountValue(ctx context.Context, tenantID, accountID uuid.UUID) (float64, error) {
	positions, err := s.repo.GetPositionsByAccount(ctx, tenantID, accountID)
	if err != nil {
		return 0, fmt.Errorf("failed to get positions: %w", err)
	}

	totalValueRUB := 0.0
	for _, pos := range positions {
		asset, _ := s.repo.GetAsset(ctx, tenantID, pos.AssetID)
		if asset == nil {
			fmt.Println("Asset not found:", pos.AssetID.String())
			continue
		}

		// Получаем текущую цену
		latestPrice, _ := s.repo.GetLatestPrice(ctx, pos.AssetID)
		if latestPrice == nil {
			// Если цены нет, используем среднюю стоимость покупки
			value := pos.Quantity * pos.AverageCost
			valueRUB, _ := s.currencyConverter.ConvertToRUB(value, pos.Currency)
			totalValueRUB += valueRUB
			continue
		}

		value := pos.Quantity * latestPrice.Close
		valueRUB, _ := s.currencyConverter.ConvertToRUB(value, asset.Currency)
		totalValueRUB += valueRUB
	}

	return totalValueRUB, nil
}

// AccountPnL представляет PnL счёта
type AccountPnL struct {
	UnrealizedPnL  float64 `json:"unrealized_pnl"`  // Нереализованная прибыль/убыток
	AfterTaxPnL    float64 `json:"after_tax_pnl"`   // После налогов
	ReturnPct      float64 `json:"return_pct"`      // Доходность в процентах
	TotalInvested  float64 `json:"total_invested"`  // Общая сумма инвестиций
}

// CalculateAccountPnL рассчитывает PnL счёта с учётом налогов
func (s *InvestmentService) CalculateAccountPnL(ctx context.Context, tenantID, accountID uuid.UUID, taxRate float64) (*AccountPnL, error) {
	positions, err := s.repo.GetPositionsByAccount(ctx, tenantID, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get positions: %w", err)
	}

	totalPnLRUB := 0.0
	totalInvestedRUB := 0.0

	for _, pos := range positions {
		asset, _ := s.repo.GetAsset(ctx, tenantID, pos.AssetID)
		if asset == nil {
			continue
		}

		// Получаем текущую цену
		latestPrice, _ := s.repo.GetLatestPrice(ctx, pos.AssetID)
		if latestPrice == nil {
			// Если цены нет, PnL = 0
			continue
		}

		// Рассчитываем PnL позиции
		pnl := pos.Quantity * (latestPrice.Close - pos.AverageCost)
		
		// Конвертируем в рубли
		pnlRUB, _ := s.currencyConverter.ConvertToRUB(pnl, asset.Currency)
		totalPnLRUB += pnlRUB

		invested := pos.Quantity * pos.AverageCost
		investedRUB, _ := s.currencyConverter.ConvertToRUB(invested, pos.Currency)
		totalInvestedRUB += investedRUB
	}

	afterTaxPnL := totalPnLRUB * (1 - taxRate)

	// Рассчитываем доходность
	returnPct := 0.0
	if totalInvestedRUB > 0 {
		returnPct = (totalPnLRUB / totalInvestedRUB) * 100
	}

	return &AccountPnL{
		UnrealizedPnL: totalPnLRUB,
		AfterTaxPnL:   afterTaxPnL,
		ReturnPct:     returnPct,
		TotalInvested: totalInvestedRUB,
	}, nil
}

// GetPositionsWithDetails получает позиции с деталями (цена, PnL и т.д.)
func (s *InvestmentService) GetPositionsWithDetails(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.PositionWithDetails, error) {
	return s.repo.GetPositionsWithDetails(ctx, tenantID, accountID)
}

// Portfolio Management

func (s *InvestmentService) CreatePortfolio(ctx context.Context, tenantID uuid.UUID, portfolio *models.Portfolio) error {
	portfolio.ID = uuid.New()
	portfolio.TenantID = tenantID
	portfolio.CreatedAt = time.Now()
	portfolio.UpdatedAt = time.Now()
	return s.repo.CreatePortfolio(ctx, portfolio)
}

func (s *InvestmentService) GetPortfolio(ctx context.Context, tenantID, id uuid.UUID) (*models.Portfolio, error) {
	return s.repo.GetPortfolio(ctx, tenantID, id)
}

func (s *InvestmentService) ListPortfolios(ctx context.Context, tenantID uuid.UUID) ([]*models.Portfolio, error) {
	return s.repo.ListPortfolios(ctx, tenantID)
}

func (s *InvestmentService) UpdatePortfolio(ctx context.Context, tenantID uuid.UUID, portfolio *models.Portfolio) error {
	portfolio.TenantID = tenantID
	portfolio.UpdatedAt = time.Now()
	return s.repo.UpdatePortfolio(ctx, portfolio)
}

func (s *InvestmentService) DeletePortfolio(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.repo.DeletePortfolio(ctx, tenantID, id)
}

// Portfolio Composition

func (s *InvestmentService) AddAssetToPortfolio(ctx context.Context, tenantID uuid.UUID, composition *models.PortfolioComposition) error {
	composition.ID = uuid.New()
	composition.CreatedAt = time.Now()
	composition.UpdatedAt = time.Now()
	return s.repo.AddAssetToPortfolio(ctx, composition)
}

func (s *InvestmentService) RemoveAssetFromPortfolio(ctx context.Context, tenantID, portfolioID, accountID, assetID uuid.UUID) error {
	return s.repo.RemoveAssetFromPortfolio(ctx, portfolioID, accountID, assetID)
}

func (s *InvestmentService) GetPortfolioAssets(ctx context.Context, tenantID, portfolioID uuid.UUID) ([]*models.PortfolioCompositionWithDetails, error) {
	return s.repo.GetPortfolioAssets(ctx, tenantID, portfolioID)
}

// Portfolio Calculations

func (s *InvestmentService) CalculatePortfolioValue(ctx context.Context, tenantID, portfolioID uuid.UUID) (float64, error) {
	assets, err := s.repo.GetPortfolioAssets(ctx, tenantID, portfolioID)
	if err != nil {
		return 0, fmt.Errorf("failed to get portfolio assets: %w", err)
	}

	totalValueRUB := 0.0
	for _, asset := range assets {
		if asset.CurrentPrice == nil {
			continue
		}
		value := asset.Quantity * *asset.CurrentPrice
		
		// Получаем актив для конвертации валюты
		assetModel, err := s.repo.GetAsset(ctx, tenantID, asset.AssetID)
		if err != nil {
			s.logger.Warn("failed to get asset", zap.Error(err))
			continue
		}
		
		valueRUB, err := s.currencyConverter.ConvertToRUB(value, assetModel.Currency)
		if err != nil {
			s.logger.Warn("failed to convert currency", zap.Error(err))
			valueRUB = value // Fallback
		}
		totalValueRUB += valueRUB
	}

	return totalValueRUB, nil
}

func (s *InvestmentService) CalculatePortfolioAllocation(ctx context.Context, tenantID, portfolioID uuid.UUID) ([]*models.AssetAllocation, error) {
	assets, err := s.repo.GetPortfolioAssets(ctx, tenantID, portfolioID)
	if err != nil {
		return nil, fmt.Errorf("failed to get portfolio assets: %w", err)
	}

	// Группируем по типам активов
	typeMap := make(map[string]*models.AssetAllocation)
	totalValue := 0.0

	for _, asset := range assets {
		if asset.CurrentPrice == nil {
			continue
		}
		value := asset.Quantity * *asset.CurrentPrice
		
		// Получаем актив для конвертации валюты
		assetModel, err := s.repo.GetAsset(ctx, tenantID, asset.AssetID)
		if err != nil {
			s.logger.Warn("failed to get asset", zap.Error(err))
			continue
		}
		
		valueRUB, err := s.currencyConverter.ConvertToRUB(value, assetModel.Currency)
		if err != nil {
			s.logger.Warn("failed to convert currency", zap.Error(err))
			valueRUB = value // Fallback
		}

		if alloc, exists := typeMap[asset.AssetType]; exists {
			alloc.Value += valueRUB
			alloc.Count++
		} else {
			typeMap[asset.AssetType] = &models.AssetAllocation{
				AssetType: asset.AssetType,
				Value:     valueRUB,
				Count:     1,
			}
		}
		totalValue += valueRUB
	}

	// Вычисляем проценты
	allocations := make([]*models.AssetAllocation, 0, len(typeMap))
	for _, alloc := range typeMap {
		if totalValue > 0 {
			alloc.Percentage = (alloc.Value / totalValue) * 100
		}
		allocations = append(allocations, alloc)
	}

	return allocations, nil
}

// PortfolioPnL представляет PnL портфеля
type PortfolioPnL struct {
	UnrealizedPnL  float64 `json:"unrealized_pnl"`
	AfterTaxPnL    float64 `json:"after_tax_pnl"`
	ReturnPct      float64 `json:"return_pct"`
	TotalInvested  float64 `json:"total_invested"`
}

func (s *InvestmentService) CalculatePortfolioPnL(ctx context.Context, tenantID, portfolioID uuid.UUID, taxRate, commissionRate float64) (*PortfolioPnL, error) {
	assets, err := s.repo.GetPortfolioAssets(ctx, tenantID, portfolioID)
	if err != nil {
		return nil, fmt.Errorf("failed to get portfolio assets: %w", err)
	}

	totalPnLRUB := 0.0
	totalInvestedRUB := 0.0

	for _, asset := range assets {
		if asset.CurrentPrice == nil {
			continue
		}

		positions, err := s.repo.GetPositions(ctx, tenantID, asset.AccountID)
		if err != nil {
			s.logger.Warn("failed to get positions", zap.Error(err))
			continue
		}

		for _, pos := range positions {
			if pos.AssetID != asset.AssetID {
				continue
			}

			pnl := pos.Quantity * (*asset.CurrentPrice - pos.AverageCost)
			
			assetModel, err := s.repo.GetAsset(ctx, tenantID, pos.AssetID)
			if err != nil {
				s.logger.Warn("failed to get asset", zap.Error(err))
				continue
			}
			
			pnlRUB, err := s.currencyConverter.ConvertToRUB(pnl, assetModel.Currency)
			if err != nil {
				pnlRUB = pnl // Fallback
			}
			totalPnLRUB += pnlRUB

			// Рассчитываем инвестированную сумму
			invested := pos.Quantity * pos.AverageCost
			investedRUB, err := s.currencyConverter.ConvertToRUB(invested, pos.Currency)
			if err != nil {
				investedRUB = invested // Fallback
			}
			totalInvestedRUB += investedRUB
		}
	}

	// commissionRate - это процент от PnL (например, 0.01 = 1%)
	commission := totalPnLRUB * commissionRate
	afterCommissionPnL := totalPnLRUB - commission
	
	afterTaxPnL := afterCommissionPnL * (1 - taxRate)
	returnPct := 0.0
	if totalInvestedRUB > 0 {
		returnPct = (totalPnLRUB / totalInvestedRUB) * 100
	}

	return &PortfolioPnL{
		UnrealizedPnL: totalPnLRUB,
		AfterTaxPnL:   afterTaxPnL,
		ReturnPct:     returnPct,
		TotalInvested: totalInvestedRUB,
	}, nil
}

// Price History & Volatility

func (s *InvestmentService) GetPriceHistory(ctx context.Context, assetID uuid.UUID, days int) ([]*models.AssetPrice, error) {
	to := time.Now()
	from := to.AddDate(0, 0, -days)
	return s.repo.GetPriceHistory(ctx, assetID, from, to)
}

func (s *InvestmentService) CalculateVolatility(ctx context.Context, assetID uuid.UUID, days int) (float64, error) {
	prices, err := s.GetPriceHistory(ctx, assetID, days)
	if err != nil {
		return 0, fmt.Errorf("failed to get price history: %w", err)
	}

	if len(prices) < 2 {
		return 0, fmt.Errorf("insufficient price data")
	}

	returns := make([]float64, 0, len(prices)-1)
	for i := 1; i < len(prices); i++ {
		if prices[i-1].Close > 0 && prices[i].Close > 0 {
			simpleReturn := (prices[i].Close - prices[i-1].Close) / prices[i-1].Close
			returns = append(returns, simpleReturn)
		}
	}
	
	if len(returns) == 0 {
		return 0, fmt.Errorf("insufficient valid price data for volatility calculation")
	}

	mean := 0.0
	for _, r := range returns {
		mean += r
	}
	mean /= float64(len(returns))
	variance := 0.0
	for _, r := range returns {
		variance += (r - mean) * (r - mean)
	}
	variance /= float64(len(returns))
	stdDev := variance

	// Годовая волатильность (предполагаем 252 торговых дня в году)
	// Умножаем на sqrt(252) для перехода от дневной к годовой волатильности
	// stdDev уже является стандартным отклонением дневных доходностей
	tradingDaysPerYear := 252.0
	annualVolatility := stdDev * math.Sqrt(tradingDaysPerYear)

	return annualVolatility, nil
}

// Benchmark Comparison

type BenchmarkComparison struct {
	PortfolioReturn     float64 `json:"portfolio_return"`
	BenchmarkReturn     float64 `json:"benchmark_return"`
	PortfolioVolatility float64 `json:"portfolio_volatility"`
	Alpha               float64 `json:"alpha"`
	Beta                float64 `json:"beta"`
	SharpeRatio         float64 `json:"sharpe_ratio"`
}

func (s *InvestmentService) CompareWithBenchmark(ctx context.Context, tenantID, portfolioID uuid.UUID, period string) (*BenchmarkComparison, error) {
	// Упрощенная реализация - возвращаем заглушку
	// В production нужно получать данные бенчмарка из внешнего API
	return &BenchmarkComparison{
		PortfolioReturn:     0.0,
		BenchmarkReturn:     0.0,
		PortfolioVolatility: 0.0,
		Alpha:               0.0,
		Beta:                1.0,
		SharpeRatio:         0.0,
	}, nil
}

// Portfolio Optimization

type AssetWeight struct {
	AssetID uuid.UUID `json:"asset_id"`
	Weight  float64   `json:"weight"`
}

type OptimizationResult struct {
	Weights       []AssetWeight `json:"weights"`
	ExpectedReturn float64      `json:"expected_return"`
	Volatility     float64      `json:"volatility"`
	SharpeRatio    float64      `json:"sharpe_ratio"`
}

func (s *InvestmentService) OptimizePortfolio(ctx context.Context, tenantID, portfolioID uuid.UUID, riskFreeRate float64) (*OptimizationResult, error) {
	// Упрощенная реализация - равномерное распределение
	assets, err := s.repo.GetPortfolioAssets(ctx, tenantID, portfolioID)
	if err != nil {
		return nil, fmt.Errorf("failed to get portfolio assets: %w", err)
	}

	if len(assets) == 0 {
		return nil, fmt.Errorf("portfolio is empty")
	}

	// Равномерное распределение
	weight := 1.0 / float64(len(assets))
	weights := make([]AssetWeight, 0, len(assets))
	for _, asset := range assets {
		weights = append(weights, AssetWeight{
			AssetID: asset.AssetID,
			Weight:  weight * 100.0, // В процентах
		})
	}

	return &OptimizationResult{
		Weights:        weights,
		ExpectedReturn: 0.0,
		Volatility:     0.0,
		SharpeRatio:    0.0,
	}, nil
}
