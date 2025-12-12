package models

import (
	"time"

	"github.com/google/uuid"
)

// InvestmentAccount представляет инвестиционный счет
type InvestmentAccount struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	TenantID    uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	Name        string     `json:"name" db:"name"`
	Type        string     `json:"type" db:"type"` // brokerage, ira, 401k, etc
	Broker      string     `json:"broker" db:"broker"`
	AccountNumber *string  `json:"account_number,omitempty" db:"account_number"`
	Currency    string     `json:"currency" db:"currency"`
	IsActive    bool       `json:"is_active" db:"is_active"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// Asset представляет финансовый актив
type Asset struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	TenantID    uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	Ticker      string     `json:"ticker" db:"ticker"`
	Name        string     `json:"name" db:"name"`
	AssetType   string     `json:"asset_type" db:"asset_type"` // stock, bond, etf, crypto, etc
	Currency    string     `json:"currency" db:"currency"`
	Exchange    *string    `json:"exchange,omitempty" db:"exchange"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// AssetPrice представляет цену актива на определенную дату
type AssetPrice struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	AssetID   uuid.UUID  `json:"asset_id" db:"asset_id"`
	Date      time.Time  `json:"date" db:"date"`
	Open      *float64   `json:"open,omitempty" db:"open"`
	High      *float64   `json:"high,omitempty" db:"high"`
	Low       *float64   `json:"low,omitempty" db:"low"`
	Close     float64    `json:"close" db:"close"`
	Volume    *int64     `json:"volume,omitempty" db:"volume"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

// Position представляет позицию (владение активом)
type Position struct {
	ID                uuid.UUID  `json:"id" db:"id"`
	TenantID          uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	AccountID         uuid.UUID  `json:"account_id" db:"account_id"`
	AssetID           uuid.UUID  `json:"asset_id" db:"asset_id"`
	Quantity          float64    `json:"quantity" db:"quantity"`
	AverageCost       float64    `json:"average_cost" db:"average_cost"` // Средняя цена покупки
	Currency          string     `json:"currency" db:"currency"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updated_at"`
}

// PositionWithDetails позиция с деталями актива
type PositionWithDetails struct {
	Position
	AssetTicker    string   `json:"asset_ticker"`
	AssetName      string   `json:"asset_name"`
	AssetType      string   `json:"asset_type"`
	CurrentPrice   *float64 `json:"current_price,omitempty"`
	MarketValue    *float64 `json:"market_value,omitempty"`
	TotalCost      float64  `json:"total_cost"`
	UnrealizedPL   *float64 `json:"unrealized_pl,omitempty"` // Unrealized Profit/Loss
	UnrealizedPLPct *float64 `json:"unrealized_pl_pct,omitempty"`
}

// PortfolioSummary сводка по портфелю
type PortfolioSummary struct {
	TotalValue       float64  `json:"total_value"`
	TotalCost        float64  `json:"total_cost"`
	TotalPL          float64  `json:"total_pl"`
	TotalPLPct       float64  `json:"total_pl_pct"`
	DayChange        float64  `json:"day_change"`
	DayChangePct     float64  `json:"day_change_pct"`
	PositionsCount   int      `json:"positions_count"`
	Currency         string   `json:"currency"`
}

// AssetAllocation распределение активов
type AssetAllocation struct {
	AssetType   string  `json:"asset_type"`
	Value       float64 `json:"value"`
	Percentage  float64 `json:"percentage"`
	Count       int     `json:"count"`
}

// InvestmentTransaction транзакция с активами
type InvestmentTransaction struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	TenantID    uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	AccountID   uuid.UUID  `json:"account_id" db:"account_id"`
	AssetID     uuid.UUID  `json:"asset_id" db:"asset_id"`
	Type        string     `json:"type" db:"type"` // buy, sell, dividend, split
	Quantity    float64    `json:"quantity" db:"quantity"`
	Price       float64    `json:"price" db:"price"`
	Fee         *float64   `json:"fee,omitempty" db:"fee"`
	Total       float64    `json:"total" db:"total"`
	Currency    string     `json:"currency" db:"currency"`
	Date        time.Time  `json:"date" db:"date"`
	Description *string    `json:"description,omitempty" db:"description"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// InvestmentTransactionCreate запрос на создание транзакции
type InvestmentTransactionCreate struct {
	AccountID   uuid.UUID  `json:"account_id"`
	AssetID     uuid.UUID  `json:"asset_id"`
	Type        string     `json:"type"`
	Quantity    float64    `json:"quantity"`
	Price       float64    `json:"price"`
	Fee         *float64   `json:"fee,omitempty"`
	Currency    string     `json:"currency"`
	Date        time.Time  `json:"date"`
	Description *string    `json:"description,omitempty"`
}

// Portfolio представляет портфель инвестиций
type Portfolio struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	TenantID    uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	Name        string     `json:"name" db:"name"`
	Description *string    `json:"description,omitempty" db:"description"`
	Benchmark   *string    `json:"benchmark,omitempty" db:"benchmark"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// PortfolioComposition представляет актив в портфеле
type PortfolioComposition struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	PortfolioID     uuid.UUID  `json:"portfolio_id" db:"portfolio_id"`
	AccountID       uuid.UUID  `json:"account_id" db:"account_id"`
	AssetID         uuid.UUID  `json:"asset_id" db:"asset_id"`
	TargetPercentage float64   `json:"target_percentage" db:"target_percentage"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}

// PortfolioCompositionWithDetails представляет актив в портфеле с деталями
type PortfolioCompositionWithDetails struct {
	PortfolioComposition
	AssetTicker    string    `json:"asset_ticker"`
	AssetName      string    `json:"asset_name"`
	AssetType      string    `json:"asset_type"`
	CurrentPrice   *float64  `json:"current_price,omitempty"`
	Quantity       float64   `json:"quantity"`
	CurrentValue   float64   `json:"current_value"`
}

// PortfolioSnapshot представляет снапшот портфеля на определённый момент времени
type PortfolioSnapshot struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	TenantID    uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	PortfolioID *uuid.UUID `json:"portfolio_id,omitempty" db:"portfolio_id"`
	Time        time.Time  `json:"time" db:"time"`
	Snapshot    []byte     `json:"snapshot" db:"snapshot"` // JSONB в БД, но в Go это []byte
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

// PortfolioHistory представляет историю PnL и NAV портфеля
type PortfolioHistory struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	TenantID    uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	PortfolioID *uuid.UUID `json:"portfolio_id,omitempty" db:"portfolio_id"`
	Time        time.Time  `json:"time" db:"time"`
	PnL         float64    `json:"pnl" db:"pnl"`
	NAV         float64    `json:"nav" db:"nav"`
	Currency    string     `json:"currency" db:"currency"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

// OptimizeJob представляет задачу оптимизации портфеля
type OptimizeJob struct {
	JobID               uuid.UUID  `json:"job_id" db:"job_id"`
	TenantID            uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	PortfolioID         *uuid.UUID `json:"portfolio_id,omitempty" db:"portfolio_id"`
	Status              string     `json:"status" db:"status"` // pending, running, completed, failed
	Method              string     `json:"method" db:"method"` // mpt, black_litterman, etc
	Params              []byte     `json:"params" db:"params"` // JSONB в БД
	Result              []byte     `json:"result,omitempty" db:"result"` // JSONB в БД
	ErrorMessage        *string    `json:"error_message,omitempty" db:"error_message"`
	EstimatedTimeSeconds *int      `json:"estimated_time_seconds,omitempty" db:"estimated_time_seconds"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at" db:"updated_at"`
	CompletedAt         *time.Time `json:"completed_at,omitempty" db:"completed_at"`
}

// OptimizeRequest запрос на оптимизацию портфеля
type OptimizeRequest struct {
	SchemaVersion string                 `json:"schema_version"`
	UserID        uuid.UUID              `json:"user_id"`
	Method        string                 `json:"method"`
	Constraints   map[string]interface{} `json:"constraints"`
	Budget        float64                `json:"budget"`
}

// OptimizeResponse ответ на запрос оптимизации
type OptimizeResponse struct {
	JobID                uuid.UUID `json:"job_id"`
	EstimatedTimeSeconds int       `json:"estimated_time_seconds"`
}