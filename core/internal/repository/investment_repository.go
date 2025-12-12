package repository

import (
	"context"
	"core/internal/models"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type investmentRepo struct {
	db *pgxpool.Pool
}

func NewInvestmentRepository(db *pgxpool.Pool) InvestmentRepository {
	return &investmentRepo{db: db}
}

// Accounts

func (r *investmentRepo) CreateAccount(ctx context.Context, account *models.InvestmentAccount) error {
	query := `
		INSERT INTO investment_accounts (id, tenant_id, name, type, broker, account_number, currency, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.Exec(ctx, query,
		account.ID, account.TenantID, account.Name, account.Type, account.Broker,
		account.AccountNumber, account.Currency, account.IsActive, account.CreatedAt, account.UpdatedAt,
	)
	return err
}

func (r *investmentRepo) GetAccount(ctx context.Context, tenantID, id uuid.UUID) (*models.InvestmentAccount, error) {
	query := `
		SELECT id, tenant_id, name, type, broker, account_number, currency, is_active, created_at, updated_at
		FROM investment_accounts
		WHERE id = $1 AND tenant_id = $2
	`
	var acc models.InvestmentAccount
	err := r.db.QueryRow(ctx, query, id, tenantID).Scan(
		&acc.ID, &acc.TenantID, &acc.Name, &acc.Type, &acc.Broker,
		&acc.AccountNumber, &acc.Currency, &acc.IsActive, &acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &acc, nil
}

func (r *investmentRepo) ListAccounts(ctx context.Context, tenantID uuid.UUID) ([]*models.InvestmentAccount, error) {
	query := `
		SELECT id, tenant_id, name, type, broker, account_number, currency, is_active, created_at, updated_at
		FROM investment_accounts
		WHERE tenant_id = $1
		ORDER BY name
	`
	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*models.InvestmentAccount
	for rows.Next() {
		var acc models.InvestmentAccount
		err := rows.Scan(
			&acc.ID, &acc.TenantID, &acc.Name, &acc.Type, &acc.Broker,
			&acc.AccountNumber, &acc.Currency, &acc.IsActive, &acc.CreatedAt, &acc.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, &acc)
	}
	return accounts, nil
}

func (r *investmentRepo) UpdateAccount(ctx context.Context, account *models.InvestmentAccount) error {
	query := `
		UPDATE investment_accounts
		SET name = $1, type = $2, broker = $3, account_number = $4, currency = $5, is_active = $6, updated_at = $7
		WHERE id = $8 AND tenant_id = $9
	`
	_, err := r.db.Exec(ctx, query,
		account.Name, account.Type, account.Broker, account.AccountNumber,
		account.Currency, account.IsActive, account.UpdatedAt, account.ID, account.TenantID,
	)
	return err
}

func (r *investmentRepo) DeleteAccount(ctx context.Context, tenantID, id uuid.UUID) error {
	query := `DELETE FROM investment_accounts WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.Exec(ctx, query, id, tenantID)
	return err
}

// Assets

func (r *investmentRepo) CreateAsset(ctx context.Context, asset *models.Asset) error {
	query := `
		INSERT INTO assets (id, tenant_id, ticker, name, asset_type, currency, exchange, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Exec(ctx, query,
		asset.ID, asset.TenantID, asset.Ticker, asset.Name, asset.AssetType,
		asset.Currency, asset.Exchange, asset.CreatedAt, asset.UpdatedAt,
	)
	return err
}

func (r *investmentRepo) GetAsset(ctx context.Context, tenantID, id uuid.UUID) (*models.Asset, error) {
	query := `
		SELECT id, tenant_id, ticker, name, asset_type, currency, exchange, created_at, updated_at
		FROM assets
		WHERE id = $1 AND tenant_id = $2
	`
	var asset models.Asset
	err := r.db.QueryRow(ctx, query, id, tenantID).Scan(
		&asset.ID, &asset.TenantID, &asset.Ticker, &asset.Name, &asset.AssetType,
		&asset.Currency, &asset.Exchange, &asset.CreatedAt, &asset.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &asset, nil
}

func (r *investmentRepo) GetAssetByTicker(ctx context.Context, tenantID uuid.UUID, ticker string) (*models.Asset, error) {
	query := `
		SELECT id, tenant_id, ticker, name, asset_type, currency, exchange, created_at, updated_at
		FROM assets
		WHERE ticker = $1 AND tenant_id = $2
	`
	var asset models.Asset
	err := r.db.QueryRow(ctx, query, ticker, tenantID).Scan(
		&asset.ID, &asset.TenantID, &asset.Ticker, &asset.Name, &asset.AssetType,
		&asset.Currency, &asset.Exchange, &asset.CreatedAt, &asset.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &asset, nil
}

func (r *investmentRepo) ListAssets(ctx context.Context, tenantID uuid.UUID) ([]*models.Asset, error) {
	query := `
		SELECT id, tenant_id, ticker, name, asset_type, currency, exchange, created_at, updated_at
		FROM assets
		WHERE tenant_id = $1
		ORDER BY ticker
	`
	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []*models.Asset
	for rows.Next() {
		var asset models.Asset
		err := rows.Scan(
			&asset.ID, &asset.TenantID, &asset.Ticker, &asset.Name, &asset.AssetType,
			&asset.Currency, &asset.Exchange, &asset.CreatedAt, &asset.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		assets = append(assets, &asset)
	}
	return assets, nil
}

func (r *investmentRepo) UpdateAssetPrice(ctx context.Context, price *models.AssetPrice) error {
	query := `
		INSERT INTO asset_prices (id, asset_id, date, open, high, low, close, volume, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (asset_id, date) DO UPDATE SET
			open = EXCLUDED.open,
			high = EXCLUDED.high,
			low = EXCLUDED.low,
			close = EXCLUDED.close,
			volume = EXCLUDED.volume
	`
	_, err := r.db.Exec(ctx, query,
		price.ID, price.AssetID, price.Date, price.Open, price.High,
		price.Low, price.Close, price.Volume, price.CreatedAt,
	)
	return err
}

func (r *investmentRepo) GetLatestPrice(ctx context.Context, assetID uuid.UUID) (*models.AssetPrice, error) {
	query := `
		SELECT id, asset_id, date, open, high, low, close, volume, created_at
		FROM asset_prices
		WHERE asset_id = $1
		ORDER BY date DESC
		LIMIT 1
	`
	var price models.AssetPrice
	err := r.db.QueryRow(ctx, query, assetID).Scan(
		&price.ID, &price.AssetID, &price.Date, &price.Open, &price.High,
		&price.Low, &price.Close, &price.Volume, &price.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &price, nil
}

// Transactions

func (r *investmentRepo) CreateTransaction(ctx context.Context, tx *models.InvestmentTransaction) error {
	// Start transaction
	pgTx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer pgTx.Rollback(ctx)

	// Insert transaction
	query := `
		INSERT INTO investment_transactions (id, tenant_id, account_id, asset_id, type, quantity, price, fee, total, currency, date, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`
	_, err = pgTx.Exec(ctx, query,
		tx.ID, tx.TenantID, tx.AccountID, tx.AssetID, tx.Type, tx.Quantity,
		tx.Price, tx.Fee, tx.Total, tx.Currency, tx.Date, tx.Description,
		tx.CreatedAt, tx.UpdatedAt,
	)
	if err != nil {
		return err
	}

	// Update position
	// Logic depends on transaction type (buy/sell)
	// For simplicity, we'll just update the position quantity and average cost
	// In a real app, this logic is more complex (FIFO, LIFO, etc.)
	
	// Check if position exists
	posQuery := `SELECT id, quantity, average_cost FROM positions WHERE account_id = $1 AND asset_id = $2`
	var posID uuid.UUID
	var currentQty float64
	var currentAvgCost float64
	
	err = pgTx.QueryRow(ctx, posQuery, tx.AccountID, tx.AssetID).Scan(&posID, &currentQty, &currentAvgCost)
	
	if err != nil {
		// Position doesn't exist, create it if it's a buy
		if tx.Type == "buy" {
			newPosID := uuid.New()
			insPosQuery := `
				INSERT INTO positions (id, tenant_id, account_id, asset_id, quantity, average_cost, currency, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			`
			_, err = pgTx.Exec(ctx, insPosQuery,
				newPosID, tx.TenantID, tx.AccountID, tx.AssetID, tx.Quantity, tx.Price, tx.Currency, tx.CreatedAt, tx.UpdatedAt,
			)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("cannot sell asset without position")
		}
	} else {
		// Position exists, update it
		var newQty float64
		var newAvgCost float64

		if tx.Type == "buy" {
			totalCost := (currentQty * currentAvgCost) + (tx.Quantity * tx.Price)
			newQty = currentQty + tx.Quantity
			if newQty > 0 {
				newAvgCost = totalCost / newQty
			}
		} else if tx.Type == "sell" {
			newQty = currentQty - tx.Quantity
			newAvgCost = currentAvgCost // Average cost doesn't change on sell
			if newQty < 0 {
				return fmt.Errorf("insufficient quantity to sell")
			}
		} else {
			// Handle other types (dividend, split, etc.)
			// For now, ignore
			newQty = currentQty
			newAvgCost = currentAvgCost
		}

		if newQty == 0 {
			// Delete position if quantity is 0
			delPosQuery := `DELETE FROM positions WHERE id = $1`
			_, err = pgTx.Exec(ctx, delPosQuery, posID)
			if err != nil {
				return err
			}
		} else {
			updPosQuery := `
				UPDATE positions SET quantity = $1, average_cost = $2, updated_at = $3 WHERE id = $4
			`
			_, err = pgTx.Exec(ctx, updPosQuery, newQty, newAvgCost, tx.UpdatedAt, posID)
			if err != nil {
				return err
			}
		}
	}

	return pgTx.Commit(ctx)
}

func (r *investmentRepo) ListTransactions(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.InvestmentTransaction, error) {
	query := `
		SELECT id, tenant_id, account_id, asset_id, type, quantity, price, fee, total, currency, date, description, created_at, updated_at
		FROM investment_transactions
		WHERE tenant_id = $1 AND account_id = $2
		ORDER BY date DESC
	`
	rows, err := r.db.Query(ctx, query, tenantID, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []*models.InvestmentTransaction
	for rows.Next() {
		var tx models.InvestmentTransaction
		err := rows.Scan(
			&tx.ID, &tx.TenantID, &tx.AccountID, &tx.AssetID, &tx.Type, &tx.Quantity,
			&tx.Price, &tx.Fee, &tx.Total, &tx.Currency, &tx.Date, &tx.Description,
			&tx.CreatedAt, &tx.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		txs = append(txs, &tx)
	}
	return txs, nil
}

// Positions & Portfolio

func (r *investmentRepo) GetPositions(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.Position, error) {
	query := `
		SELECT id, tenant_id, account_id, asset_id, quantity, average_cost, currency, created_at, updated_at
		FROM positions
		WHERE tenant_id = $1 AND account_id = $2
	`
	rows, err := r.db.Query(ctx, query, tenantID, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var positions []*models.Position
	for rows.Next() {
		var pos models.Position
		err := rows.Scan(
			&pos.ID, &pos.TenantID, &pos.AccountID, &pos.AssetID, &pos.Quantity,
			&pos.AverageCost, &pos.Currency, &pos.CreatedAt, &pos.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		positions = append(positions, &pos)
	}
	return positions, nil
}

func (r *investmentRepo) UpdatePosition(ctx context.Context, position *models.Position) error {
	query := `
		UPDATE positions
		SET quantity = $1, average_cost = $2, updated_at = $3
		WHERE id = $4 AND tenant_id = $5
	`
	_, err := r.db.Exec(ctx, query,
		position.Quantity, position.AverageCost, position.UpdatedAt, position.ID, position.TenantID,
	)
	return err
}

func (r *investmentRepo) GetPositionsByAccount(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.Position, error) {
	// Алиас для GetPositions
	return r.GetPositions(ctx, tenantID, accountID)
}

func (r *investmentRepo) GetPositionsWithDetails(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.PositionWithDetails, error) {
	query := `
		SELECT 
			p.id, p.tenant_id, p.account_id, p.asset_id, p.quantity, p.average_cost, p.currency,
			p.created_at, p.updated_at,
			a.ticker, a.name, a.asset_type,
			ap.close as current_price
		FROM positions p
		JOIN assets a ON p.asset_id = a.id
		LEFT JOIN LATERAL (
			SELECT close
			FROM asset_prices
			WHERE asset_id = a.id
			ORDER BY date DESC
			LIMIT 1
		) ap ON true
		WHERE p.tenant_id = $1 AND p.account_id = $2
	`
	rows, err := r.db.Query(ctx, query, tenantID, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var positions []*models.PositionWithDetails
	for rows.Next() {
		var pos models.PositionWithDetails
		var currentPrice *float64
		err := rows.Scan(
			&pos.ID, &pos.TenantID, &pos.AccountID, &pos.AssetID, &pos.Quantity,
			&pos.AverageCost, &pos.Currency, &pos.CreatedAt, &pos.UpdatedAt,
			&pos.AssetTicker, &pos.AssetName, &pos.AssetType,
			&currentPrice,
		)
		if err != nil {
			return nil, err
		}

		pos.CurrentPrice = currentPrice
		pos.TotalCost = pos.Quantity * pos.AverageCost

		if currentPrice != nil {
			marketValue := pos.Quantity * *currentPrice
			pos.MarketValue = &marketValue
			
			unrealizedPL := marketValue - pos.TotalCost
			pos.UnrealizedPL = &unrealizedPL
			
			if pos.TotalCost > 0 {
				plPct := (unrealizedPL / pos.TotalCost) * 100
				pos.UnrealizedPLPct = &plPct
			}
		}

		positions = append(positions, &pos)
	}
	return positions, nil
}

func (r *investmentRepo) GetPortfolioSummary(ctx context.Context, tenantID uuid.UUID) (*models.PortfolioSummary, error) {
	// This is a complex query that needs to join positions with latest prices
	// For now, we'll return a basic summary based on cost basis
	// Real implementation requires fetching latest prices
	
	query := `
		SELECT 
			COALESCE(SUM(quantity * average_cost), 0) as total_cost,
			COUNT(*) as positions_count
		FROM positions
		WHERE tenant_id = $1
	`
	
	var summary models.PortfolioSummary
	err := r.db.QueryRow(ctx, query, tenantID).Scan(&summary.TotalCost, &summary.PositionsCount)
	if err != nil {
		return nil, err
	}
	
	summary.TotalValue = summary.TotalCost
	summary.Currency = "USD"
	
	return &summary, nil
}

// Portfolios

func (r *investmentRepo) CreatePortfolio(ctx context.Context, portfolio *models.Portfolio) error {
	query := `
		INSERT INTO portfolios (id, tenant_id, name, description, benchmark, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Exec(ctx, query,
		portfolio.ID, portfolio.TenantID, portfolio.Name, portfolio.Description,
		portfolio.Benchmark, portfolio.CreatedAt, portfolio.UpdatedAt,
	)
	return err
}

func (r *investmentRepo) GetPortfolio(ctx context.Context, tenantID, id uuid.UUID) (*models.Portfolio, error) {
	query := `
		SELECT id, tenant_id, name, description, benchmark, created_at, updated_at
		FROM portfolios
		WHERE id = $1 AND tenant_id = $2
	`
	var portfolio models.Portfolio
	err := r.db.QueryRow(ctx, query, id, tenantID).Scan(
		&portfolio.ID, &portfolio.TenantID, &portfolio.Name, &portfolio.Description,
		&portfolio.Benchmark, &portfolio.CreatedAt, &portfolio.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &portfolio, nil
}

func (r *investmentRepo) ListPortfolios(ctx context.Context, tenantID uuid.UUID) ([]*models.Portfolio, error) {
	query := `
		SELECT id, tenant_id, name, description, benchmark, created_at, updated_at
		FROM portfolios
		WHERE tenant_id = $1
		ORDER BY name
	`
	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var portfolios []*models.Portfolio
	for rows.Next() {
		var portfolio models.Portfolio
		err := rows.Scan(
			&portfolio.ID, &portfolio.TenantID, &portfolio.Name, &portfolio.Description,
			&portfolio.Benchmark, &portfolio.CreatedAt, &portfolio.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		portfolios = append(portfolios, &portfolio)
	}
	return portfolios, nil
}

func (r *investmentRepo) UpdatePortfolio(ctx context.Context, portfolio *models.Portfolio) error {
	query := `
		UPDATE portfolios
		SET name = $1, description = $2, benchmark = $3, updated_at = $4
		WHERE id = $5 AND tenant_id = $6
	`
	_, err := r.db.Exec(ctx, query,
		portfolio.Name, portfolio.Description, portfolio.Benchmark,
		portfolio.UpdatedAt, portfolio.ID, portfolio.TenantID,
	)
	return err
}

func (r *investmentRepo) DeletePortfolio(ctx context.Context, tenantID, id uuid.UUID) error {
	query := `DELETE FROM portfolios WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.Exec(ctx, query, id, tenantID)
	return err
}

// Portfolio Composition

func (r *investmentRepo) AddAssetToPortfolio(ctx context.Context, composition *models.PortfolioComposition) error {
	query := `
		INSERT INTO portfolio_composition (id, portfolio_id, account_id, asset_id, target_percentage, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (portfolio_id, account_id, asset_id) DO UPDATE
		SET target_percentage = EXCLUDED.target_percentage, updated_at = EXCLUDED.updated_at
	`
	_, err := r.db.Exec(ctx, query,
		composition.ID, composition.PortfolioID, composition.AccountID, composition.AssetID,
		composition.TargetPercentage, composition.CreatedAt, composition.UpdatedAt,
	)
	return err
}

func (r *investmentRepo) RemoveAssetFromPortfolio(ctx context.Context, portfolioID, accountID, assetID uuid.UUID) error {
	query := `
		DELETE FROM portfolio_composition
		WHERE portfolio_id = $1 AND account_id = $2 AND asset_id = $3
	`
	_, err := r.db.Exec(ctx, query, portfolioID, accountID, assetID)
	return err
}

func (r *investmentRepo) GetPortfolioAssets(ctx context.Context, tenantID, portfolioID uuid.UUID) ([]*models.PortfolioCompositionWithDetails, error) {
	query := `
		SELECT 
			pc.id, pc.portfolio_id, pc.account_id, pc.asset_id, pc.target_percentage,
			pc.created_at, pc.updated_at,
			a.ticker, a.name, a.asset_type,
			ap.close as current_price,
			p.quantity,
			COALESCE(p.quantity * ap.close, 0) as current_value
		FROM portfolio_composition pc
		JOIN assets a ON pc.asset_id = a.id
		LEFT JOIN positions p ON pc.account_id = p.account_id AND pc.asset_id = p.asset_id
		LEFT JOIN LATERAL (
			SELECT close
			FROM asset_prices
			WHERE asset_id = a.id
			ORDER BY date DESC
			LIMIT 1
		) ap ON true
		WHERE pc.portfolio_id = $1 AND a.tenant_id = $2
	`
	rows, err := r.db.Query(ctx, query, portfolioID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []*models.PortfolioCompositionWithDetails
	for rows.Next() {
		var comp models.PortfolioCompositionWithDetails
		var currentPrice *float64
		var quantity float64
		var currentValue float64
		err := rows.Scan(
			&comp.ID, &comp.PortfolioID, &comp.AccountID, &comp.AssetID, &comp.TargetPercentage,
			&comp.CreatedAt, &comp.UpdatedAt,
			&comp.AssetTicker, &comp.AssetName, &comp.AssetType,
			&currentPrice, &quantity, &currentValue,
		)
		if err != nil {
			return nil, err
		}
		comp.CurrentPrice = currentPrice
		comp.Quantity = quantity
		comp.CurrentValue = currentValue
		assets = append(assets, &comp)
	}
	return assets, nil
}

// Portfolio Snapshots & History

func (r *investmentRepo) CreatePortfolioSnapshot(ctx context.Context, snapshot *models.PortfolioSnapshot) error {
	query := `
		INSERT INTO portfolio_snapshots (id, tenant_id, portfolio_id, time, snapshot, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.Exec(ctx, query,
		snapshot.ID, snapshot.TenantID, snapshot.PortfolioID, snapshot.Time,
		snapshot.Snapshot, snapshot.CreatedAt,
	)
	return err
}

func (r *investmentRepo) GetLatestPortfolioSnapshot(ctx context.Context, tenantID uuid.UUID, portfolioID *uuid.UUID) (*models.PortfolioSnapshot, error) {
	var query string
	var args []interface{}
	
	if portfolioID != nil {
		query = `
			SELECT id, tenant_id, portfolio_id, time, snapshot, created_at
			FROM portfolio_snapshots
			WHERE tenant_id = $1 AND portfolio_id = $2
			ORDER BY time DESC
			LIMIT 1
		`
		args = []interface{}{tenantID, portfolioID}
	} else {
		query = `
			SELECT id, tenant_id, portfolio_id, time, snapshot, created_at
			FROM portfolio_snapshots
			WHERE tenant_id = $1
			ORDER BY time DESC
			LIMIT 1
		`
		args = []interface{}{tenantID}
	}
	
	var snapshot models.PortfolioSnapshot
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&snapshot.ID, &snapshot.TenantID, &snapshot.PortfolioID, &snapshot.Time,
		&snapshot.Snapshot, &snapshot.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}

func (r *investmentRepo) CreatePortfolioHistory(ctx context.Context, history *models.PortfolioHistory) error {
	query := `
		INSERT INTO portfolio_history (id, tenant_id, portfolio_id, time, pnl, nav, currency, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		history.ID, history.TenantID, history.PortfolioID, history.Time,
		history.PnL, history.NAV, history.Currency, history.CreatedAt,
	)
	return err
}

func (r *investmentRepo) GetPortfolioHistory(ctx context.Context, tenantID uuid.UUID, portfolioID *uuid.UUID, from, to time.Time) ([]*models.PortfolioHistory, error) {
	var query string
	var args []interface{}
	
	if portfolioID != nil {
		query = `
			SELECT id, tenant_id, portfolio_id, time, pnl, nav, currency, created_at
			FROM portfolio_history
			WHERE tenant_id = $1 AND portfolio_id = $2 AND time >= $3 AND time <= $4
			ORDER BY time ASC
		`
		args = []interface{}{tenantID, portfolioID, from, to}
	} else {
		query = `
			SELECT id, tenant_id, portfolio_id, time, pnl, nav, currency, created_at
			FROM portfolio_history
			WHERE tenant_id = $1 AND time >= $2 AND time <= $3
			ORDER BY time ASC
		`
		args = []interface{}{tenantID, from, to}
	}
	
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []*models.PortfolioHistory
	for rows.Next() {
		var h models.PortfolioHistory
		err := rows.Scan(
			&h.ID, &h.TenantID, &h.PortfolioID, &h.Time,
			&h.PnL, &h.NAV, &h.Currency, &h.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		history = append(history, &h)
	}
	return history, nil
}

// Optimization Jobs

func (r *investmentRepo) CreateOptimizeJob(ctx context.Context, job *models.OptimizeJob) error {
	query := `
		INSERT INTO optimize_jobs (job_id, tenant_id, portfolio_id, status, method, params, result, error_message, estimated_time_seconds, created_at, updated_at, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.db.Exec(ctx, query,
		job.JobID, job.TenantID, job.PortfolioID, job.Status, job.Method,
		job.Params, job.Result, job.ErrorMessage, job.EstimatedTimeSeconds,
		job.CreatedAt, job.UpdatedAt, job.CompletedAt,
	)
	return err
}

func (r *investmentRepo) GetOptimizeJob(ctx context.Context, tenantID, jobID uuid.UUID) (*models.OptimizeJob, error) {
	query := `
		SELECT job_id, tenant_id, portfolio_id, status, method, params, result, error_message, estimated_time_seconds, created_at, updated_at, completed_at
		FROM optimize_jobs
		WHERE job_id = $1 AND tenant_id = $2
	`
	var job models.OptimizeJob
	err := r.db.QueryRow(ctx, query, jobID, tenantID).Scan(
		&job.JobID, &job.TenantID, &job.PortfolioID, &job.Status, &job.Method,
		&job.Params, &job.Result, &job.ErrorMessage, &job.EstimatedTimeSeconds,
		&job.CreatedAt, &job.UpdatedAt, &job.CompletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *investmentRepo) UpdateOptimizeJob(ctx context.Context, job *models.OptimizeJob) error {
	query := `
		UPDATE optimize_jobs
		SET status = $1, result = $2, error_message = $3, estimated_time_seconds = $4, updated_at = $5, completed_at = $6
		WHERE job_id = $7 AND tenant_id = $8
	`
	_, err := r.db.Exec(ctx, query,
		job.Status, job.Result, job.ErrorMessage, job.EstimatedTimeSeconds,
		job.UpdatedAt, job.CompletedAt, job.JobID, job.TenantID,
	)
	return err
}

func (r *investmentRepo) ListOptimizeJobs(ctx context.Context, tenantID uuid.UUID, portfolioID *uuid.UUID, status *string) ([]*models.OptimizeJob, error) {
	query := `
		SELECT job_id, tenant_id, portfolio_id, status, method, params, result, error_message, estimated_time_seconds, created_at, updated_at, completed_at
		FROM optimize_jobs
		WHERE tenant_id = $1
	`
	args := []interface{}{tenantID}
	argIdx := 2
	
	if portfolioID != nil {
		query += fmt.Sprintf(" AND portfolio_id = $%d", argIdx)
		args = append(args, *portfolioID)
		argIdx++
	}
	if status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, *status)
		argIdx++
	}
	
	query += " ORDER BY created_at DESC"
	
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*models.OptimizeJob
	for rows.Next() {
		var job models.OptimizeJob
		err := rows.Scan(
			&job.JobID, &job.TenantID, &job.PortfolioID, &job.Status, &job.Method,
			&job.Params, &job.Result, &job.ErrorMessage, &job.EstimatedTimeSeconds,
			&job.CreatedAt, &job.UpdatedAt, &job.CompletedAt,
		)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, &job)
	}
	return jobs, nil
}

// Price History

func (r *investmentRepo) GetPriceHistory(ctx context.Context, assetID uuid.UUID, from, to time.Time) ([]*models.AssetPrice, error) {
	query := `
		SELECT id, asset_id, date, open, high, low, close, volume, created_at
		FROM asset_prices
		WHERE asset_id = $1 AND date >= $2 AND date <= $3
		ORDER BY date ASC
	`
	rows, err := r.db.Query(ctx, query, assetID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prices []*models.AssetPrice
	for rows.Next() {
		var price models.AssetPrice
		err := rows.Scan(
			&price.ID, &price.AssetID, &price.Date,
			&price.Open, &price.High, &price.Low, &price.Close, &price.Volume,
			&price.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		prices = append(prices, &price)
	}
	return prices, nil
}
