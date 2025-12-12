package repository

import (
	"context"
	"core/internal/config"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// Repositories holds all repository interfaces
type Repositories struct {
	Transaction      TransactionRepository
	Account          AccountRepository
	Bank             BankRepository
	Category         CategoryRepository
	Supercategory    SupercategoryRepository
	Goal             GoalRepository
	BatchJob         BatchJobRepository
	Outbox           OutboxRepository
	Analytics        AnalyticsRepository
	Auth             AuthRepository
	ProcessedEvent   ProcessedEventRepository
	DLQ              DLQRepository
	Investment       InvestmentRepository
	ViewRefresh      ViewRefreshRepository
	db               *pgxpool.Pool
}

func NewRepositories(cfg *config.Config, logger *zap.Logger) (*Repositories, error) {
	// Используем pgDoorman для приложений (или прямое подключение если отключен)
	dsn := cfg.GetDatabaseDSN()
	
	logger.Info("connecting to database",
		zap.String("host", cfg.Database.Host),
		zap.Int("port", cfg.Database.Port),
		zap.Bool("use_doorman", cfg.Database.UseDoorman),
	)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("successfully connected to database",
		zap.Bool("use_doorman", cfg.Database.UseDoorman),
	)

	return &Repositories{
		Transaction:    &transactionRepo{db: pool},
		Account:        &accountRepo{db: pool},
		Bank:           &bankRepo{db: pool},
		Category:       &categoryRepo{db: pool},
		Supercategory:  &supercategoryRepo{db: pool},
		Goal:           &goalRepo{db: pool},
		BatchJob:       &batchJobRepo{db: pool},
		Outbox:         &outboxRepo{db: pool},
		Analytics:      &analyticsRepo{db: pool},
		Auth:           &authRepo{db: pool},
		ProcessedEvent: &processedEventRepo{db: pool},
		DLQ:            &dlqRepo{db: pool},
		Investment:     NewInvestmentRepository(pool),
		ViewRefresh:    NewViewRefreshRepository(pool),
		db:             pool,
	}, nil
}

// DB returns the database connection pool
func (r *Repositories) DB() *pgxpool.Pool {
	return r.db
}

func (r *Repositories) Close() {
	r.db.Close()
}

// NewTestRepositories создает репозитории для тестирования напрямую из connection pool
// Используется в тестах, где не нужна полная конфигурация
func NewTestRepositories(db *pgxpool.Pool) *Repositories {
	return &Repositories{
		Transaction:    &transactionRepo{db: db},
		Account:        &accountRepo{db: db},
		Bank:           &bankRepo{db: db},
		Category:       &categoryRepo{db: db},
		Supercategory:  &supercategoryRepo{db: db},
		Goal:           &goalRepo{db: db},
		BatchJob:       &batchJobRepo{db: db},
		Outbox:         &outboxRepo{db: db},
		Analytics:      &analyticsRepo{db: db},
		Auth:           &authRepo{db: db},
		ProcessedEvent: &processedEventRepo{db: db},
		DLQ:            &dlqRepo{db: db},
		Investment:     NewInvestmentRepository(db),
		ViewRefresh:    NewViewRefreshRepository(db),
		db:             db,
	}
}

