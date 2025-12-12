package repository

import (
	"context"
	"core/internal/models"
	"time"

	"github.com/google/uuid"
)

// TransactionRepository определяет интерфейс для работы с транзакциями
type TransactionRepository interface {
	Create(ctx context.Context, tx *models.Transaction) error
	CreateBatch(ctx context.Context, tenantID uuid.UUID, transactions []*models.Transaction) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Transaction, error)
	List(ctx context.Context, tenantID uuid.UUID, filter models.TransactionFilter) ([]*models.Transaction, int, error)
	Update(ctx context.Context, tenantID, id uuid.UUID, patch models.TransactionPatch) (*models.Transaction, error)
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
	GetByExternalID(ctx context.Context, tenantID uuid.UUID, externalID string) (*models.Transaction, error)
}

// AccountRepository определяет интерфейс для работы со счетами
type AccountRepository interface {
	Create(ctx context.Context, account *models.Account) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Account, error)
	List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*models.Account, error)
	Update(ctx context.Context, tenantID, id uuid.UUID, account *models.Account) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
	Exists(ctx context.Context, tenantID, id uuid.UUID) (bool, error)
}

// BankRepository определяет интерфейс для работы с банками
type BankRepository interface {
	Create(ctx context.Context, bank *models.Bank) error
	List(ctx context.Context, tenantID uuid.UUID) ([]*models.Bank, error)
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Bank, error)
	Update(ctx context.Context, tenantID, id uuid.UUID, name string) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
}

// CategoryRepository определяет интерфейс для работы с категориями
type CategoryRepository interface {
	Create(ctx context.Context, category *models.Category) error
	List(ctx context.Context, tenantID uuid.UUID) ([]*models.Category, error)
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Category, error)
	Update(ctx context.Context, tenantID, id uuid.UUID, category *models.Category) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
}

// SupercategoryRepository определяет интерфейс для работы с надкатегориями
type SupercategoryRepository interface {
	Create(ctx context.Context, supercategory *models.Supercategory) error
	List(ctx context.Context, tenantID uuid.UUID) ([]*models.Supercategory, error)
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Supercategory, error)
	Update(ctx context.Context, tenantID, id uuid.UUID, supercategory *models.Supercategory) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
}

// GoalRepository определяет интерфейс для работы с целями
type GoalRepository interface {
	Create(ctx context.Context, goal *models.Goal) error
	List(ctx context.Context, tenantID uuid.UUID) ([]*models.Goal, error)
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Goal, error)
	Update(ctx context.Context, tenantID, id uuid.UUID, goal *models.Goal) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
	GetByAccountID(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.Goal, error)
	UpdateBalance(ctx context.Context, tenantID, goalID uuid.UUID, amount float64) error
	AddContribution(ctx context.Context, tenantID, goalID uuid.UUID, date models.GoalContribution) error
	GetContributions(ctx context.Context, tenantID, goalID uuid.UUID) ([]*models.GoalContribution, error)
}

// BatchJobRepository определяет интерфейс для работы с batch jobs
type BatchJobRepository interface {
	Create(ctx context.Context, job *models.BatchJob) error
	GetByClientRequestID(ctx context.Context, tenantID uuid.UUID, clientRequestID string) (*models.BatchJob, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string, transactionCount int) error
}

// OutboxRepository определяет интерфейс для работы с outbox events
type OutboxRepository interface {
	Create(ctx context.Context, event *models.OutboxEvent) error
	GetUnsent(ctx context.Context, limit int) ([]*models.OutboxEvent, error)
	MarkSent(ctx context.Context, id uuid.UUID) error
	IncrementRetry(ctx context.Context, id uuid.UUID) error
}

// AnalyticsRepository определяет интерфейс для аналитики
type AnalyticsRepository interface {
	GetSummary(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) (*models.AnalyticsSummary, error)
	GetCategoryAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.CategoryAggregation, error)
	GetMonthlyTrends(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.MonthlyTrend, error)
	GetTopCategories(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter, limit int, categoryType string) ([]*models.TopCategory, error)
	GetAccountAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.AccountAggregation, error)
	GetBankAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.BankAggregation, error)
}

// InvestmentRepository определяет интерфейс для инвестиций
type InvestmentRepository interface {
	// Accounts
	CreateAccount(ctx context.Context, account *models.InvestmentAccount) error
	GetAccount(ctx context.Context, tenantID, id uuid.UUID) (*models.InvestmentAccount, error)
	ListAccounts(ctx context.Context, tenantID uuid.UUID) ([]*models.InvestmentAccount, error)
	UpdateAccount(ctx context.Context, account *models.InvestmentAccount) error
	DeleteAccount(ctx context.Context, tenantID, id uuid.UUID) error

	// Assets
	CreateAsset(ctx context.Context, asset *models.Asset) error
	GetAsset(ctx context.Context, tenantID, id uuid.UUID) (*models.Asset, error)
	GetAssetByTicker(ctx context.Context, tenantID uuid.UUID, ticker string) (*models.Asset, error)
	ListAssets(ctx context.Context, tenantID uuid.UUID) ([]*models.Asset, error)
	UpdateAssetPrice(ctx context.Context, price *models.AssetPrice) error
	GetLatestPrice(ctx context.Context, assetID uuid.UUID) (*models.AssetPrice, error)

	// Transactions
	CreateTransaction(ctx context.Context, tx *models.InvestmentTransaction) error
	ListTransactions(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.InvestmentTransaction, error)

	// Positions & Portfolio
	GetPositions(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.Position, error)
	GetPositionsWithDetails(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.PositionWithDetails, error)
	UpdatePosition(ctx context.Context, position *models.Position) error
	GetPortfolioSummary(ctx context.Context, tenantID uuid.UUID) (*models.PortfolioSummary, error)
	GetPositionsByAccount(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.Position, error)

	// Portfolios
	CreatePortfolio(ctx context.Context, portfolio *models.Portfolio) error
	GetPortfolio(ctx context.Context, tenantID, id uuid.UUID) (*models.Portfolio, error)
	ListPortfolios(ctx context.Context, tenantID uuid.UUID) ([]*models.Portfolio, error)
	UpdatePortfolio(ctx context.Context, portfolio *models.Portfolio) error
	DeletePortfolio(ctx context.Context, tenantID, id uuid.UUID) error

	// Portfolio Composition
	AddAssetToPortfolio(ctx context.Context, composition *models.PortfolioComposition) error
	RemoveAssetFromPortfolio(ctx context.Context, portfolioID, accountID, assetID uuid.UUID) error
	GetPortfolioAssets(ctx context.Context, tenantID, portfolioID uuid.UUID) ([]*models.PortfolioCompositionWithDetails, error)

	// Portfolio Snapshots & History
	CreatePortfolioSnapshot(ctx context.Context, snapshot *models.PortfolioSnapshot) error
	GetLatestPortfolioSnapshot(ctx context.Context, tenantID uuid.UUID, portfolioID *uuid.UUID) (*models.PortfolioSnapshot, error)
	CreatePortfolioHistory(ctx context.Context, history *models.PortfolioHistory) error
	GetPortfolioHistory(ctx context.Context, tenantID uuid.UUID, portfolioID *uuid.UUID, from, to time.Time) ([]*models.PortfolioHistory, error)

	// Optimization Jobs
	CreateOptimizeJob(ctx context.Context, job *models.OptimizeJob) error
	GetOptimizeJob(ctx context.Context, tenantID, jobID uuid.UUID) (*models.OptimizeJob, error)
	UpdateOptimizeJob(ctx context.Context, job *models.OptimizeJob) error
	ListOptimizeJobs(ctx context.Context, tenantID uuid.UUID, portfolioID *uuid.UUID, status *string) ([]*models.OptimizeJob, error)

	// Price History
	GetPriceHistory(ctx context.Context, assetID uuid.UUID, from, to time.Time) ([]*models.AssetPrice, error)
}

// AuthRepository определяет интерфейс для аутентификации
type AuthRepository interface {
	CreateTenant(ctx context.Context, tenant *models.Tenant) error
	GetTenantByID(ctx context.Context, id uuid.UUID) (*models.Tenant, error)
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	UpdateUserRoles(ctx context.Context, userID uuid.UUID, roles []string) error
	CreateRefreshToken(ctx context.Context, token *models.RefreshToken) error
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*models.RefreshToken, error)
	DeleteRefreshToken(ctx context.Context, id uuid.UUID) error
	DeleteExpiredRefreshTokens(ctx context.Context, userID uuid.UUID) error
}

// ProcessedEventRepository определяет интерфейс для отслеживания обработанных событий (идемпотентность)
type ProcessedEventRepository interface {
	IsProcessed(ctx context.Context, eventID uuid.UUID) (bool, error)
	MarkProcessed(ctx context.Context, eventID uuid.UUID, eventType string) error
}

// DLQRepository определяет интерфейс для Dead Letter Queue
type DLQRepository interface {
	Add(ctx context.Context, event *models.DLQEvent) error
	GetRetryable(ctx context.Context, limit int) ([]*models.DLQEvent, error)
	MarkRetried(ctx context.Context, id uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
}

