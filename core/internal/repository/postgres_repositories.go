package repository

import (
	"context"
	"core/internal/models"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Separate repository types to avoid method name conflicts

type transactionRepo struct {
	db *pgxpool.Pool
}

type accountRepo struct {
	db *pgxpool.Pool
}

type bankRepo struct {
	db *pgxpool.Pool
}

type categoryRepo struct {
	db *pgxpool.Pool
}

type supercategoryRepo struct {
	db *pgxpool.Pool
}

type goalRepo struct {
	db *pgxpool.Pool
}

type batchJobRepo struct {
	db *pgxpool.Pool
}

type outboxRepo struct {
	db *pgxpool.Pool
}

type analyticsRepo struct {
	db *pgxpool.Pool
}

type authRepo struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) AuthRepository {
	return &authRepo{db: db}
}

type processedEventRepo struct {
	db *pgxpool.Pool
}

type dlqRepo struct {
	db *pgxpool.Pool
}

// Helper function to convert pgtype.Time to HH:MM:SS string format
func timeToString(t pgtype.Time) string {
	if !t.Valid {
		return "00:00:00"
	}
	// pgtype.Time.Microseconds contains microseconds since midnight
	microseconds := t.Microseconds
	hours := microseconds / 3600000000
	minutes := (microseconds % 3600000000) / 60000000
	seconds := (microseconds % 60000000) / 1000000
	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}

// TransactionRepository implementation

func (r *transactionRepo) Create(ctx context.Context, tx *models.Transaction) error {
	query := `
		INSERT INTO transactions (
			id, tenant_id, external_id, account_id, category_id, amount,
			transaction_date, transaction_time, description, receipt,
			currency, exchange_rate, predicted_category_id, predicted_confidence
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	_, err := r.db.Exec(ctx, query,
		tx.ID, tx.TenantID, tx.ExternalID, tx.AccountID, tx.CategoryID, tx.Amount,
		tx.TransactionDate, tx.TransactionTime, tx.Description, tx.Receipt,
		tx.Currency, tx.ExchangeRate, tx.PredictedCategoryID, tx.PredictedConfidence,
	)
	return err
}

func (r *transactionRepo) CreateBatch(ctx context.Context, tenantID uuid.UUID, transactions []*models.Transaction) error {
	batch := &pgx.Batch{}
	
	for _, tx := range transactions {
		batch.Queue(`
			INSERT INTO transactions (
				id, tenant_id, external_id, account_id, category_id, amount,
				transaction_date, transaction_time, description, receipt,
				currency, exchange_rate, predicted_category_id, predicted_confidence
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
			ON CONFLICT (tenant_id, external_id) WHERE external_id IS NOT NULL DO NOTHING
		`,
			tx.ID, tx.TenantID, tx.ExternalID, tx.AccountID, tx.CategoryID, tx.Amount,
			tx.TransactionDate, tx.TransactionTime, tx.Description, tx.Receipt,
			tx.Currency, tx.ExchangeRate, tx.PredictedCategoryID, tx.PredictedConfidence,
		)
	}

	br := r.db.SendBatch(ctx, batch)
	defer br.Close()

	for range transactions {
		_, err := br.Exec()
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *transactionRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Transaction, error) {
	query := `
		SELECT id, tenant_id, external_id, account_id, category_id, amount,
			transaction_date, transaction_time, description, receipt,
			currency, exchange_rate, predicted_category_id, predicted_confidence,
			created_at, updated_at
		FROM transactions
		WHERE id = $1 AND tenant_id = $2
	`

	var tx models.Transaction
	var transactionTime pgtype.Time
	err := r.db.QueryRow(ctx, query, id, tenantID).Scan(
		&tx.ID, &tx.TenantID, &tx.ExternalID, &tx.AccountID, &tx.CategoryID, &tx.Amount,
		&tx.TransactionDate, &transactionTime, &tx.Description, &tx.Receipt,
		&tx.Currency, &tx.ExchangeRate, &tx.PredictedCategoryID, &tx.PredictedConfidence,
		&tx.CreatedAt, &tx.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("transaction not found")
		}
		return nil, err
	}
	// Convert pgtype.Time to string (HH:MM:SS format)
	if transactionTime.Valid {
		hours := transactionTime.Microseconds / 3600000000
		minutes := (transactionTime.Microseconds % 3600000000) / 60000000
		seconds := (transactionTime.Microseconds % 60000000) / 1000000
		tx.TransactionTime = fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	} else {
		tx.TransactionTime = "00:00:00"
	}

	return &tx, nil
}

func (r *transactionRepo) GetByExternalID(ctx context.Context, tenantID uuid.UUID, externalID string) (*models.Transaction, error) {
	query := `
		SELECT id, tenant_id, external_id, account_id, category_id, amount,
			transaction_date, transaction_time, description, receipt,
			currency, exchange_rate, predicted_category_id, predicted_confidence,
			created_at, updated_at
		FROM transactions
		WHERE tenant_id = $1 AND external_id = $2
	`

	var tx models.Transaction
	var transactionTime pgtype.Time
	err := r.db.QueryRow(ctx, query, tenantID, externalID).Scan(
		&tx.ID, &tx.TenantID, &tx.ExternalID, &tx.AccountID, &tx.CategoryID, &tx.Amount,
		&tx.TransactionDate, &transactionTime, &tx.Description, &tx.Receipt,
		&tx.Currency, &tx.ExchangeRate, &tx.PredictedCategoryID, &tx.PredictedConfidence,
		&tx.CreatedAt, &tx.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("transaction not found")
		}
		return nil, err
	}
	// Convert pgtype.Time to string (HH:MM:SS format)
	if transactionTime.Valid {
		hours := transactionTime.Microseconds / 3600000000
		minutes := (transactionTime.Microseconds % 3600000000) / 60000000
		seconds := (transactionTime.Microseconds % 60000000) / 1000000
		tx.TransactionTime = fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	} else {
		tx.TransactionTime = "00:00:00"
	}

	return &tx, nil
}

func (r *transactionRepo) List(ctx context.Context, tenantID uuid.UUID, filter models.TransactionFilter) ([]*models.Transaction, int, error) {
	where := "WHERE tenant_id = $1"
	args := []interface{}{tenantID}
	argPos := 2

	if filter.From != nil {
		// Convert time.Time to date-only for PostgreSQL DATE comparison
		fromDate := time.Date(filter.From.Year(), filter.From.Month(), filter.From.Day(), 0, 0, 0, 0, time.UTC)
		where += fmt.Sprintf(" AND transaction_date >= $%d", argPos)
		args = append(args, fromDate)
		argPos++
	}
	if filter.To != nil {
		// Convert time.Time to date-only for PostgreSQL DATE comparison
		toDate := time.Date(filter.To.Year(), filter.To.Month(), filter.To.Day(), 0, 0, 0, 0, time.UTC)
		where += fmt.Sprintf(" AND transaction_date <= $%d", argPos)
		args = append(args, toDate)
		argPos++
	}
	if filter.AccountID != nil {
		where += fmt.Sprintf(" AND account_id = $%d", argPos)
		args = append(args, *filter.AccountID)
		argPos++
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM transactions " + where
	var total int
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count transactions: %w", err)
	}

	// Get transactions
	query := fmt.Sprintf(`
		SELECT id, tenant_id, external_id, account_id, category_id, amount,
			transaction_date, transaction_time, description, receipt,
			currency, exchange_rate, predicted_category_id, predicted_confidence,
			created_at, updated_at
		FROM transactions
		%s
		ORDER BY transaction_date DESC, transaction_time DESC
		LIMIT $%d OFFSET $%d
	`, where, argPos, argPos+1)

	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query transactions: %w", err)
	}
	defer rows.Close()

	var transactions []*models.Transaction
	for rows.Next() {
		var tx models.Transaction
		var transactionTime pgtype.Time
		err := rows.Scan(
			&tx.ID, &tx.TenantID, &tx.ExternalID, &tx.AccountID, &tx.CategoryID, &tx.Amount,
			&tx.TransactionDate, &transactionTime, &tx.Description, &tx.Receipt,
			&tx.Currency, &tx.ExchangeRate, &tx.PredictedCategoryID, &tx.PredictedConfidence,
			&tx.CreatedAt, &tx.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan transaction: %w", err)
		}
		// Convert pgtype.Time to string (HH:MM:SS format)
		tx.TransactionTime = timeToString(transactionTime)
		transactions = append(transactions, &tx)
	}

	return transactions, total, nil
}

func (r *transactionRepo) Update(ctx context.Context, tenantID, id uuid.UUID, patch models.TransactionPatch) (*models.Transaction, error) {
	setParts := []string{}
	args := []interface{}{}
	argPos := 1

	if patch.CategoryID != nil {
		setParts = append(setParts, fmt.Sprintf("category_id = $%d", argPos))
		args = append(args, *patch.CategoryID)
		argPos++
	}
	if patch.Description != nil {
		setParts = append(setParts, fmt.Sprintf("description = $%d", argPos))
		args = append(args, *patch.Description)
		argPos++
	}
	if patch.PredictedCategoryID != nil {
		setParts = append(setParts, fmt.Sprintf("predicted_category_id = $%d", argPos))
		args = append(args, *patch.PredictedCategoryID)
		argPos++
	}
	if patch.PredictedConfidence != nil {
		setParts = append(setParts, fmt.Sprintf("predicted_confidence = $%d", argPos))
		args = append(args, *patch.PredictedConfidence)
		argPos++
	}
	if patch.Confirmed != nil && *patch.Confirmed {
		// If confirmed, copy predicted to actual category
		if patch.PredictedCategoryID != nil {
			// This is handled in the service layer
		}
	}

	if len(setParts) == 0 {
		return r.GetByID(ctx, tenantID, id)
	}

	args = append(args, id, tenantID)
	query := fmt.Sprintf(`
		UPDATE transactions
		SET %s
		WHERE id = $%d AND tenant_id = $%d
		RETURNING id, tenant_id, external_id, account_id, category_id, amount,
			transaction_date, transaction_time, description, receipt,
			currency, exchange_rate, predicted_category_id, predicted_confidence,
			created_at, updated_at
	`, strings.Join(setParts, ", "), argPos, argPos+1)

	var tx models.Transaction
	var transactionTime pgtype.Time
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&tx.ID, &tx.TenantID, &tx.ExternalID, &tx.AccountID, &tx.CategoryID, &tx.Amount,
		&tx.TransactionDate, &transactionTime, &tx.Description, &tx.Receipt,
		&tx.Currency, &tx.ExchangeRate, &tx.PredictedCategoryID, &tx.PredictedConfidence,
		&tx.CreatedAt, &tx.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	// Convert pgtype.Time to string (HH:MM:SS format)
	if transactionTime.Valid {
		hours := transactionTime.Microseconds / 3600000000
		minutes := (transactionTime.Microseconds % 3600000000) / 60000000
		seconds := (transactionTime.Microseconds % 60000000) / 1000000
		tx.TransactionTime = fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	} else {
		tx.TransactionTime = "00:00:00"
	}

	return &tx, nil
}

func (r *transactionRepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	query := "DELETE FROM transactions WHERE id = $1 AND tenant_id = $2"
	result, err := r.db.Exec(ctx, query, id, tenantID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("transaction not found")
	}
	return nil
}

// AccountRepository implementation

func (r *accountRepo) Create(ctx context.Context, account *models.Account) error {
	query := `
		INSERT INTO accounts (id, tenant_id, account_name, bank_id, account_type, credit_limit, interest_rate, description, currency)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Exec(ctx, query,
		account.ID, account.TenantID, account.AccountName, account.BankID,
		account.AccountType, account.CreditLimit, account.InterestRate, account.Description, account.Currency,
	)
	return err
}

func (r *accountRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Account, error) {
	query := `
		SELECT id, tenant_id, account_name, bank_id, account_type, credit_limit, interest_rate, description, currency
		FROM accounts
		WHERE id = $1 AND tenant_id = $2
	`

	var account models.Account
	err := r.db.QueryRow(ctx, query, id, tenantID).Scan(
		&account.ID, &account.TenantID, &account.AccountName, &account.BankID,
		&account.AccountType, &account.CreditLimit, &account.InterestRate, &account.Description, &account.Currency,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("account not found")
		}
		return nil, err
	}

	return &account, nil
}

func (r *accountRepo) List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*models.Account, error) {
	query := `
		SELECT id, tenant_id, account_name, bank_id, account_type, credit_limit, interest_rate, description, currency
		FROM accounts
		WHERE tenant_id = $1
		ORDER BY account_name
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, tenantID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*models.Account
	for rows.Next() {
		var account models.Account
		err := rows.Scan(
			&account.ID, &account.TenantID, &account.AccountName, &account.BankID,
			&account.AccountType, &account.CreditLimit, &account.InterestRate, &account.Description, &account.Currency,
		)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, &account)
	}

	return accounts, nil
}

func (r *accountRepo) Update(ctx context.Context, tenantID, id uuid.UUID, account *models.Account) error {
	query := `
		UPDATE accounts
		SET account_name = $1, bank_id = $2, account_type = $3, credit_limit = $4, interest_rate = $5, description = $6, currency = $7
		WHERE id = $8 AND tenant_id = $9
	`
	result, err := r.db.Exec(ctx, query,
		account.AccountName, account.BankID, account.AccountType,
		account.CreditLimit, account.InterestRate, account.Description, account.Currency,
		id, tenantID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("account not found")
	}
	return nil
}

func (r *accountRepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	query := `
		DELETE FROM accounts
		WHERE id = $1 AND tenant_id = $2
	`
	result, err := r.db.Exec(ctx, query, id, tenantID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("account not found")
	}
	return nil
}

func (r *accountRepo) Exists(ctx context.Context, tenantID, id uuid.UUID) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM accounts WHERE id = $1 AND tenant_id = $2)"
	var exists bool
	err := r.db.QueryRow(ctx, query, id, tenantID).Scan(&exists)
	return exists, err
}

// BankRepository implementation

func (r *bankRepo) Create(ctx context.Context, bank *models.Bank) error {
	// First, ensure global_entity exists for this bank name
	// Insert or get existing global_entity_id
	var globalEntityID int64
	getOrCreateQuery := `
		INSERT INTO global_entities (entity_type, name)
		VALUES ('bank', $1)
		ON CONFLICT (entity_type, name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`
	err := r.db.QueryRow(ctx, getOrCreateQuery, bank.Name).Scan(&globalEntityID)
	if err != nil {
		return fmt.Errorf("failed to get or create global entity: %w", err)
	}

	// Insert bank with global_entity_id
	query := `
		INSERT INTO banks (id, tenant_id, name, global_entity_id)
		VALUES ($1, $2, $3, $4)
	`
	_, err = r.db.Exec(ctx, query, bank.ID, bank.TenantID, bank.Name, globalEntityID)
	return err
}

func (r *bankRepo) List(ctx context.Context, tenantID uuid.UUID) ([]*models.Bank, error) {
	query := `
		SELECT id, tenant_id, name
		FROM banks
		WHERE tenant_id = $1
		ORDER BY name
	`

	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var banks []*models.Bank
	for rows.Next() {
		var bank models.Bank
		err := rows.Scan(&bank.ID, &bank.TenantID, &bank.Name)
		if err != nil {
			return nil, err
		}
		banks = append(banks, &bank)
	}

	return banks, nil
}

func (r *bankRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Bank, error) {
	query := `
		SELECT id, tenant_id, name
		FROM banks
		WHERE id = $1 AND tenant_id = $2
	`

	var bank models.Bank
	err := r.db.QueryRow(ctx, query, id, tenantID).Scan(&bank.ID, &bank.TenantID, &bank.Name)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("bank not found")
		}
		return nil, err
	}

	return &bank, nil
}

func (r *bankRepo) Update(ctx context.Context, tenantID, id uuid.UUID, name string) error {
	query := `
		UPDATE banks
		SET name = $1
		WHERE id = $2 AND tenant_id = $3
	`
	result, err := r.db.Exec(ctx, query, name, id, tenantID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("bank not found")
	}
	return nil
}

func (r *bankRepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	query := `
		DELETE FROM banks
		WHERE id = $1 AND tenant_id = $2
	`
	result, err := r.db.Exec(ctx, query, id, tenantID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("bank not found")
	}
	return nil
}

// CategoryRepository implementation

func (r *categoryRepo) Create(ctx context.Context, category *models.Category) error {
	// First, ensure global_entity exists for this category name
	// Insert or get existing global_entity_id
	var globalEntityID int64
	getOrCreateQuery := `
		INSERT INTO global_entities (entity_type, name)
		VALUES ('category', $1)
		ON CONFLICT (entity_type, name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`
	err := r.db.QueryRow(ctx, getOrCreateQuery, category.Name).Scan(&globalEntityID)
	if err != nil {
		return fmt.Errorf("failed to get or create global entity: %w", err)
	}

	// Insert category with global_entity_id
	query := `
		INSERT INTO categories (id, tenant_id, name, type, description, supercategory_id, global_entity_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err = r.db.Exec(ctx, query,
		category.ID, category.TenantID, category.Name, category.Type,
		category.Description, category.SupercategoryID, globalEntityID,
	)
	return err
}

func (r *categoryRepo) List(ctx context.Context, tenantID uuid.UUID) ([]*models.Category, error) {
	query := `
		SELECT id, tenant_id, name, type, description, supercategory_id
		FROM categories
		WHERE tenant_id = $1
		ORDER BY name
	`

	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*models.Category
	for rows.Next() {
		var cat models.Category
		err := rows.Scan(
			&cat.ID, &cat.TenantID, &cat.Name, &cat.Type,
			&cat.Description, &cat.SupercategoryID,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, &cat)
	}

	return categories, nil
}

func (r *categoryRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Category, error) {
	query := `
		SELECT id, tenant_id, name, type, description, supercategory_id
		FROM categories
		WHERE id = $1 AND tenant_id = $2
	`

	var cat models.Category
	err := r.db.QueryRow(ctx, query, id, tenantID).Scan(
		&cat.ID, &cat.TenantID, &cat.Name, &cat.Type,
		&cat.Description, &cat.SupercategoryID,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("category not found")
		}
		return nil, err
	}

	return &cat, nil
}

func (r *categoryRepo) Update(ctx context.Context, tenantID, id uuid.UUID, category *models.Category) error {
	// First, ensure global_entity exists for the new name
	// Insert or get existing global_entity_id
	var globalEntityID int64
	getOrCreateQuery := `
		INSERT INTO global_entities (entity_type, name)
		VALUES ('category', $1)
		ON CONFLICT (entity_type, name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`
	err := r.db.QueryRow(ctx, getOrCreateQuery, category.Name).Scan(&globalEntityID)
	if err != nil {
		return fmt.Errorf("failed to get or create global entity: %w", err)
	}

	// Update category with new name, type, description, supercategory_id, and global_entity_id
	query := `
		UPDATE categories
		SET name = $1, type = $2, description = $3, supercategory_id = $4, global_entity_id = $5
		WHERE id = $6 AND tenant_id = $7
	`
	result, err := r.db.Exec(ctx, query,
		category.Name, category.Type, category.Description, category.SupercategoryID, globalEntityID,
		id, tenantID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("category not found")
	}
	return nil
}

func (r *categoryRepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	query := `
		DELETE FROM categories
		WHERE id = $1 AND tenant_id = $2
	`
	result, err := r.db.Exec(ctx, query, id, tenantID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("category not found")
	}
	return nil
}

// SupercategoryRepository implementation

func (r *supercategoryRepo) Create(ctx context.Context, supercategory *models.Supercategory) error {
	// First, ensure global_entity exists for this supercategory name
	// Insert or get existing global_entity_id
	var globalEntityID int64
	getOrCreateQuery := `
		INSERT INTO global_entities (entity_type, name)
		VALUES ('supercategory', $1)
		ON CONFLICT (entity_type, name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`
	err := r.db.QueryRow(ctx, getOrCreateQuery, supercategory.Name).Scan(&globalEntityID)
	if err != nil {
		return fmt.Errorf("failed to get or create global entity: %w", err)
	}

	// Insert supercategory with global_entity_id
	query := `
		INSERT INTO supercategories (id, tenant_id, name, description, global_entity_id)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err = r.db.Exec(ctx, query,
		supercategory.ID, supercategory.TenantID, supercategory.Name, supercategory.Description, globalEntityID,
	)
	return err
}

func (r *supercategoryRepo) List(ctx context.Context, tenantID uuid.UUID) ([]*models.Supercategory, error) {
	query := `
		SELECT id, tenant_id, name, description
		FROM supercategories
		WHERE tenant_id = $1
		ORDER BY name
	`

	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var supercategories []*models.Supercategory
	for rows.Next() {
		var sc models.Supercategory
		err := rows.Scan(&sc.ID, &sc.TenantID, &sc.Name, &sc.Description)
		if err != nil {
			return nil, err
		}
		supercategories = append(supercategories, &sc)
	}

	return supercategories, nil
}

func (r *supercategoryRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Supercategory, error) {
	query := `
		SELECT id, tenant_id, name, description
		FROM supercategories
		WHERE id = $1 AND tenant_id = $2
	`

	var sc models.Supercategory
	err := r.db.QueryRow(ctx, query, id, tenantID).Scan(
		&sc.ID, &sc.TenantID, &sc.Name, &sc.Description,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("supercategory not found")
		}
		return nil, err
	}

	return &sc, nil
}

func (r *supercategoryRepo) Update(ctx context.Context, tenantID, id uuid.UUID, supercategory *models.Supercategory) error {
	// First, ensure global_entity exists for the new name
	// Insert or get existing global_entity_id
	var globalEntityID int64
	getOrCreateQuery := `
		INSERT INTO global_entities (entity_type, name)
		VALUES ('supercategory', $1)
		ON CONFLICT (entity_type, name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`
	err := r.db.QueryRow(ctx, getOrCreateQuery, supercategory.Name).Scan(&globalEntityID)
	if err != nil {
		return fmt.Errorf("failed to get or create global entity: %w", err)
	}

	// Update supercategory with new name, description, and global_entity_id
	query := `
		UPDATE supercategories
		SET name = $1, description = $2, global_entity_id = $3
		WHERE id = $4 AND tenant_id = $5
	`
	result, err := r.db.Exec(ctx, query,
		supercategory.Name, supercategory.Description, globalEntityID,
		id, tenantID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("supercategory not found")
	}
	return nil
}

func (r *supercategoryRepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	query := `
		DELETE FROM supercategories
		WHERE id = $1 AND tenant_id = $2
	`
	result, err := r.db.Exec(ctx, query, id, tenantID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("supercategory not found")
	}
	return nil
}

// GoalRepository implementation

func (r *goalRepo) Create(ctx context.Context, goal *models.Goal) error {
	query := `
		INSERT INTO goals (id, tenant_id, name, target_amount, start_date, end_date, current_balance, account_id, interest_rate, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.Exec(ctx, query,
		goal.ID, goal.TenantID, goal.Name, goal.TargetAmount, goal.StartDate,
		goal.EndDate, goal.CurrentBalance, goal.AccountID, goal.InterestRate, goal.Description,
	)
	return err
}

func (r *goalRepo) List(ctx context.Context, tenantID uuid.UUID) ([]*models.Goal, error) {
	query := `
		SELECT id, tenant_id, name, target_amount, start_date, end_date, current_balance, account_id, interest_rate, description
		FROM goals
		WHERE tenant_id = $1
		ORDER BY name
	`

	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var goals []*models.Goal
	for rows.Next() {
		var goal models.Goal
		err := rows.Scan(
			&goal.ID, &goal.TenantID, &goal.Name, &goal.TargetAmount, &goal.StartDate,
			&goal.EndDate, &goal.CurrentBalance, &goal.AccountID, &goal.InterestRate, &goal.Description,
		)
		if err != nil {
			return nil, err
		}
		goals = append(goals, &goal)
	}

	return goals, nil
}

func (r *goalRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Goal, error) {
	query := `
		SELECT id, tenant_id, name, target_amount, start_date, end_date, current_balance, account_id, interest_rate, description
		FROM goals
		WHERE id = $1 AND tenant_id = $2
	`

	var goal models.Goal
	err := r.db.QueryRow(ctx, query, id, tenantID).Scan(
		&goal.ID, &goal.TenantID, &goal.Name, &goal.TargetAmount, &goal.StartDate,
		&goal.EndDate, &goal.CurrentBalance, &goal.AccountID, &goal.InterestRate, &goal.Description,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("goal not found")
		}
		return nil, err
	}

	return &goal, nil
}

func (r *goalRepo) Update(ctx context.Context, tenantID, id uuid.UUID, goal *models.Goal) error {
	query := `
		UPDATE goals
		SET name = $1, target_amount = $2, start_date = $3, end_date = $4, account_id = $5, interest_rate = $6, description = $7
		WHERE id = $8 AND tenant_id = $9
	`
	result, err := r.db.Exec(ctx, query,
		goal.Name, goal.TargetAmount, goal.StartDate, goal.EndDate,
		goal.AccountID, goal.InterestRate, goal.Description,
		id, tenantID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("goal not found")
	}
	return nil
}

func (r *goalRepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	query := `
		DELETE FROM goals
		WHERE id = $1 AND tenant_id = $2
	`
	result, err := r.db.Exec(ctx, query, id, tenantID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("goal not found")
	}
	return nil
}

func (r *goalRepo) GetByAccountID(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.Goal, error) {
	query := `
		SELECT id, tenant_id, name, target_amount, start_date, end_date, current_balance, account_id, interest_rate, description
		FROM goals
		WHERE tenant_id = $1 AND account_id = $2
	`

	rows, err := r.db.Query(ctx, query, tenantID, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var goals []*models.Goal
	for rows.Next() {
		var goal models.Goal
		err := rows.Scan(
			&goal.ID, &goal.TenantID, &goal.Name, &goal.TargetAmount, &goal.StartDate,
			&goal.EndDate, &goal.CurrentBalance, &goal.AccountID, &goal.InterestRate, &goal.Description,
		)
		if err != nil {
			return nil, err
		}
		goals = append(goals, &goal)
	}

	return goals, nil
}

func (r *goalRepo) UpdateBalance(ctx context.Context, tenantID, goalID uuid.UUID, amount float64) error {
	query := `
		UPDATE goals
		SET current_balance = current_balance + $1
		WHERE id = $2 AND tenant_id = $3
	`
	_, err := r.db.Exec(ctx, query, amount, goalID, tenantID)
	return err
}

func (r *goalRepo) AddContribution(ctx context.Context, tenantID, goalID uuid.UUID, contribution models.GoalContribution) error {
	query := `
		INSERT INTO goal_contributions (id, tenant_id, goal_id, contribution_date, contribution_amount)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.Exec(ctx, query,
		contribution.ID, tenantID, goalID, contribution.ContributionDate, contribution.ContributionAmount,
	)
	return err
}

func (r *goalRepo) GetContributions(ctx context.Context, tenantID, goalID uuid.UUID) ([]*models.GoalContribution, error) {
	query := `
		SELECT id, goal_id, contribution_date, contribution_amount
		FROM goal_contributions
		WHERE tenant_id = $1 AND goal_id = $2
		ORDER BY contribution_date DESC
	`

	rows, err := r.db.Query(ctx, query, tenantID, goalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contributions []*models.GoalContribution
	for rows.Next() {
		var contrib models.GoalContribution
		err := rows.Scan(
			&contrib.ID, &contrib.GoalID, &contrib.ContributionDate, &contrib.ContributionAmount,
		)
		if err != nil {
			return nil, err
		}
		contributions = append(contributions, &contrib)
	}

	return contributions, nil
}

// BatchJobRepository implementation

func (r *batchJobRepo) Create(ctx context.Context, job *models.BatchJob) error {
	query := `
		INSERT INTO batch_jobs (id, tenant_id, client_request_id, status, transaction_count)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (tenant_id, client_request_id) DO NOTHING
	`
	_, err := r.db.Exec(ctx, query, job.ID, job.TenantID, job.ClientRequestID, job.Status, job.TransactionCount)
	return err
}

func (r *batchJobRepo) GetByClientRequestID(ctx context.Context, tenantID uuid.UUID, clientRequestID string) (*models.BatchJob, error) {
	query := `
		SELECT id, tenant_id, client_request_id, status, transaction_count, created_at, completed_at
		FROM batch_jobs
		WHERE tenant_id = $1 AND client_request_id = $2
	`

	var job models.BatchJob
	var completedAt sql.NullTime
	err := r.db.QueryRow(ctx, query, tenantID, clientRequestID).Scan(
		&job.ID, &job.TenantID, &job.ClientRequestID, &job.Status, &job.TransactionCount,
		&job.CreatedAt, &completedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("batch job not found")
		}
		return nil, err
	}

	if completedAt.Valid {
		job.CompletedAt = &completedAt.Time
	}

	return &job, nil
}

func (r *batchJobRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string, transactionCount int) error {
	query := `
		UPDATE batch_jobs
		SET status = $1, transaction_count = $2, completed_at = $3
		WHERE id = $4
	`
	now := time.Now()
	_, err := r.db.Exec(ctx, query, status, transactionCount, now, id)
	return err
}

// OutboxRepository implementation

func (r *outboxRepo) Create(ctx context.Context, event *models.OutboxEvent) error {
	query := `
		INSERT INTO outbox_events (id, topic, payload, created_at, retry_count, schema_version, event_key)
		VALUES ($1, $2, $3::jsonb, $4, $5, $6, $7)
	`
	payloadJSON, err := json.Marshal(event.Payload)
	if err != nil {
		return err
	}

	schemaVersion := event.SchemaVersion
	if schemaVersion == "" {
		schemaVersion = "1.0"
	}

	_, err = r.db.Exec(ctx, query, event.ID, event.Topic, payloadJSON, event.CreatedAt, event.RetryCount, schemaVersion, event.EventKey)
	return err
}

func (r *outboxRepo) GetUnsent(ctx context.Context, limit int) ([]*models.OutboxEvent, error) {
	query := `
		SELECT id, topic, payload, created_at, sent_at, retry_count, schema_version, event_key
		FROM outbox_events
		WHERE sent_at IS NULL
		ORDER BY created_at ASC
		LIMIT $1
	`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*models.OutboxEvent
	for rows.Next() {
		var event models.OutboxEvent
		var payloadJSON []byte
		var sentAt sql.NullTime
		var schemaVersion sql.NullString
		var eventKey sql.NullString
		err := rows.Scan(&event.ID, &event.Topic, &payloadJSON, &event.CreatedAt, &sentAt, &event.RetryCount, &schemaVersion, &eventKey)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(payloadJSON, &event.Payload); err != nil {
			return nil, err
		}

		if sentAt.Valid {
			event.SentAt = &sentAt.Time
		}

		if schemaVersion.Valid {
			event.SchemaVersion = schemaVersion.String
		} else {
			event.SchemaVersion = "1.0"
		}

		if eventKey.Valid {
			event.EventKey = eventKey.String
		}

		events = append(events, &event)
	}

	return events, nil
}

func (r *outboxRepo) MarkSent(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE outbox_events SET sent_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *outboxRepo) IncrementRetry(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE outbox_events SET retry_count = retry_count + 1 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

// AnalyticsRepository implementation

func (r *analyticsRepo) GetSummary(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) (*models.AnalyticsSummary, error) {
	where := "WHERE t.tenant_id = $1"
	args := []interface{}{tenantID}
	argPos := 2

	if filter.From != nil {
		where += fmt.Sprintf(" AND t.transaction_date >= $%d", argPos)
		args = append(args, *filter.From)
		argPos++
	}
	if filter.To != nil {
		where += fmt.Sprintf(" AND t.transaction_date <= $%d", argPos)
		args = append(args, *filter.To)
		argPos++
	}
	if filter.MinAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) >= $%d", argPos)
		args = append(args, *filter.MinAmount)
		argPos++
	}
	if filter.MaxAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) <= $%d", argPos)
		args = append(args, *filter.MaxAmount)
		argPos++
	}

	query := fmt.Sprintf(`
		SELECT 
			COALESCE(SUM(CASE 
				WHEN t.category_id IS NOT NULL THEN
					CASE WHEN c.type = 'income' THEN ABS(t.amount) ELSE 0 END
				ELSE
					CASE WHEN t.amount > 0 THEN t.amount ELSE 0 END
			END), 0) as total_income,
			COALESCE(SUM(CASE 
				WHEN t.category_id IS NOT NULL THEN
					CASE WHEN c.type = 'expense' THEN ABS(t.amount) ELSE 0 END
				ELSE
					CASE WHEN t.amount < 0 THEN ABS(t.amount) ELSE 0 END
			END), 0) as total_expense,
			COALESCE(SUM(t.amount), 0) as balance
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id AND t.tenant_id = c.tenant_id
		%s
	`, where)

	var summary models.AnalyticsSummary
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&summary.TotalIncome, &summary.TotalExpense, &summary.Balance,
	)
	if err != nil {
		return nil, err
	}

	return &summary, nil
}

func (r *analyticsRepo) GetCategoryAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.CategoryAggregation, error) {
	where := "WHERE t.tenant_id = $1 AND t.category_id IS NOT NULL"
	args := []interface{}{tenantID}
	argPos := 2

	if filter.From != nil {
		where += fmt.Sprintf(" AND t.transaction_date >= $%d", argPos)
		args = append(args, *filter.From)
		argPos++
	}
	if filter.To != nil {
		where += fmt.Sprintf(" AND t.transaction_date <= $%d", argPos)
		args = append(args, *filter.To)
		argPos++
	}
	if filter.MinAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) >= $%d", argPos)
		args = append(args, *filter.MinAmount)
		argPos++
	}
	if filter.MaxAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) <= $%d", argPos)
		args = append(args, *filter.MaxAmount)
		argPos++
	}

	query := fmt.Sprintf(`
		SELECT 
			c.id as category_id,
			c.name as category_name,
			SUM(t.amount) as amount,
			COUNT(*) as count
		FROM transactions t
		JOIN categories c ON t.category_id = c.id
		%s
		GROUP BY c.id, c.name
		ORDER BY amount DESC
	`, where)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var aggregations []*models.CategoryAggregation
	for rows.Next() {
		var agg models.CategoryAggregation
		err := rows.Scan(&agg.CategoryID, &agg.CategoryName, &agg.Amount, &agg.Count)
		if err != nil {
			return nil, err
		}
		aggregations = append(aggregations, &agg)
	}

	return aggregations, nil
}

func (r *analyticsRepo) GetMonthlyTrends(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.MonthlyTrend, error) {
	where := "WHERE t.tenant_id = $1"
	args := []interface{}{tenantID}
	argPos := 2

	if filter.From != nil {
		where += fmt.Sprintf(" AND t.transaction_date >= $%d", argPos)
		args = append(args, *filter.From)
		argPos++
	}
	if filter.To != nil {
		where += fmt.Sprintf(" AND t.transaction_date <= $%d", argPos)
		args = append(args, *filter.To)
		argPos++
	}
	if filter.MinAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) >= $%d", argPos)
		args = append(args, *filter.MinAmount)
		argPos++
	}
	if filter.MaxAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) <= $%d", argPos)
		args = append(args, *filter.MaxAmount)
		argPos++
	}

	query := fmt.Sprintf(`
		SELECT 
			EXTRACT(YEAR FROM t.transaction_date)::int as year,
			EXTRACT(MONTH FROM t.transaction_date)::int as month,
			COALESCE(SUM(CASE 
				WHEN t.category_id IS NOT NULL THEN
					CASE WHEN c.type = 'income' THEN ABS(t.amount) ELSE 0 END
				ELSE
					CASE WHEN t.amount > 0 THEN t.amount ELSE 0 END
			END), 0) as income,
			COALESCE(SUM(CASE 
				WHEN t.category_id IS NOT NULL THEN
					CASE WHEN c.type = 'expense' THEN ABS(t.amount) ELSE 0 END
				ELSE
					CASE WHEN t.amount < 0 THEN ABS(t.amount) ELSE 0 END
			END), 0) as expense,
			COALESCE(SUM(t.amount), 0) as balance,
			COUNT(*) as count
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id AND t.tenant_id = c.tenant_id
		%s
		GROUP BY year, month
		ORDER BY year DESC, month DESC
	`, where)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []*models.MonthlyTrend
	for rows.Next() {
		var trend models.MonthlyTrend
		err := rows.Scan(&trend.Year, &trend.Month, &trend.Income, &trend.Expense, &trend.Balance, &trend.Count)
		if err != nil {
			return nil, err
		}
		trends = append(trends, &trend)
	}

	return trends, nil
}

func (r *analyticsRepo) GetTopCategories(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter, limit int, categoryType string) ([]*models.TopCategory, error) {
	where := "WHERE t.tenant_id = $1 AND t.category_id IS NOT NULL"
	args := []interface{}{tenantID}
	argPos := 2

	// Filter by category type (income/expense)
	if categoryType != "" {
		where += fmt.Sprintf(" AND c.type = $%d", argPos)
		args = append(args, categoryType)
		argPos++
	}

	if filter.From != nil {
		where += fmt.Sprintf(" AND t.transaction_date >= $%d", argPos)
		args = append(args, *filter.From)
		argPos++
	}
	if filter.To != nil {
		where += fmt.Sprintf(" AND t.transaction_date <= $%d", argPos)
		args = append(args, *filter.To)
		argPos++
	}
	if filter.MinAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) >= $%d", argPos)
		args = append(args, *filter.MinAmount)
		argPos++
	}
	if filter.MaxAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) <= $%d", argPos)
		args = append(args, *filter.MaxAmount)
		argPos++
	}

	query := fmt.Sprintf(`
		WITH category_totals AS (
			SELECT 
				c.id as category_id,
				c.name as category_name,
				SUM(ABS(t.amount)) as amount,
				COUNT(*) as count
			FROM transactions t
			JOIN categories c ON t.category_id = c.id
			%s
			GROUP BY c.id, c.name
		),
		total_sum AS (
			SELECT SUM(amount) as total FROM category_totals
		)
		SELECT 
			ct.category_id,
			ct.category_name,
			ct.amount,
			ct.count,
			CASE WHEN ts.total > 0 THEN (ct.amount / ts.total * 100) ELSE 0 END as percentage
		FROM category_totals ct
		CROSS JOIN total_sum ts
		ORDER BY ct.amount DESC
		LIMIT $%d
	`, where, argPos)

	args = append(args, limit)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var topCategories []*models.TopCategory
	for rows.Next() {
		var top models.TopCategory
		err := rows.Scan(&top.CategoryID, &top.CategoryName, &top.Amount, &top.Count, &top.Percentage)
		if err != nil {
			return nil, err
		}
		topCategories = append(topCategories, &top)
	}

	return topCategories, nil
}

func (r *analyticsRepo) GetAccountAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.AccountAggregation, error) {
	where := "WHERE t.tenant_id = $1"
	args := []interface{}{tenantID}
	argPos := 2

	if filter.From != nil {
		where += fmt.Sprintf(" AND t.transaction_date >= $%d", argPos)
		args = append(args, *filter.From)
		argPos++
	}
	if filter.To != nil {
		where += fmt.Sprintf(" AND t.transaction_date <= $%d", argPos)
		args = append(args, *filter.To)
		argPos++
	}
	if filter.MinAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) >= $%d", argPos)
		args = append(args, *filter.MinAmount)
		argPos++
	}
	if filter.MaxAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) <= $%d", argPos)
		args = append(args, *filter.MaxAmount)
		argPos++
	}

	query := fmt.Sprintf(`
		SELECT 
			a.id as account_id,
			a.account_name,
			COALESCE(b.name, 'Unknown') as bank_name,
			SUM(t.amount) as amount,
			COUNT(*) as count,
			COALESCE(SUM(CASE 
				WHEN t.category_id IS NOT NULL THEN
					CASE WHEN c.type = 'income' THEN ABS(t.amount) ELSE 0 END
				ELSE
					CASE WHEN t.amount > 0 THEN t.amount ELSE 0 END
			END), 0) as income,
			COALESCE(SUM(CASE 
				WHEN t.category_id IS NOT NULL THEN
					CASE WHEN c.type = 'expense' THEN ABS(t.amount) ELSE 0 END
				ELSE
					CASE WHEN t.amount < 0 THEN ABS(t.amount) ELSE 0 END
			END), 0) as expense
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id AND t.tenant_id = a.tenant_id
		LEFT JOIN banks b ON a.bank_id = b.id AND a.tenant_id = b.tenant_id
		LEFT JOIN categories c ON t.category_id = c.id AND t.tenant_id = c.tenant_id
		%s
		GROUP BY a.id, a.account_name, b.name
		ORDER BY amount DESC
	`, where)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var aggregations []*models.AccountAggregation
	for rows.Next() {
		var agg models.AccountAggregation
		err := rows.Scan(&agg.AccountID, &agg.AccountName, &agg.BankName, &agg.Amount, &agg.Count, &agg.Income, &agg.Expense)
		if err != nil {
			return nil, err
		}
		aggregations = append(aggregations, &agg)
	}

	return aggregations, nil
}

func (r *analyticsRepo) GetBankAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.BankAggregation, error) {
	where := "WHERE t.tenant_id = $1"
	args := []interface{}{tenantID}
	argPos := 2

	if filter.From != nil {
		where += fmt.Sprintf(" AND t.transaction_date >= $%d", argPos)
		args = append(args, *filter.From)
		argPos++
	}
	if filter.To != nil {
		where += fmt.Sprintf(" AND t.transaction_date <= $%d", argPos)
		args = append(args, *filter.To)
		argPos++
	}
	if filter.MinAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) >= $%d", argPos)
		args = append(args, *filter.MinAmount)
		argPos++
	}
	if filter.MaxAmount != nil {
		where += fmt.Sprintf(" AND ABS(t.amount) <= $%d", argPos)
		args = append(args, *filter.MaxAmount)
		argPos++
	}

	query := fmt.Sprintf(`
		SELECT 
			b.id as bank_id,
			COALESCE(b.name, 'Unknown') as bank_name,
			SUM(t.amount) as amount,
			COUNT(*) as count,
			COALESCE(SUM(CASE 
				WHEN t.category_id IS NOT NULL THEN
					CASE WHEN c.type = 'income' THEN ABS(t.amount) ELSE 0 END
				ELSE
					CASE WHEN t.amount > 0 THEN t.amount ELSE 0 END
			END), 0) as income,
			COALESCE(SUM(CASE 
				WHEN t.category_id IS NOT NULL THEN
					CASE WHEN c.type = 'expense' THEN ABS(t.amount) ELSE 0 END
				ELSE
					CASE WHEN t.amount < 0 THEN ABS(t.amount) ELSE 0 END
			END), 0) as expense
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id AND t.tenant_id = a.tenant_id
		LEFT JOIN banks b ON a.bank_id = b.id AND a.tenant_id = b.tenant_id
		LEFT JOIN categories c ON t.category_id = c.id AND t.tenant_id = c.tenant_id
		%s
		GROUP BY b.id, b.name
		ORDER BY amount DESC
	`, where)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var aggregations []*models.BankAggregation
	for rows.Next() {
		var agg models.BankAggregation
		err := rows.Scan(&agg.BankID, &agg.BankName, &agg.Amount, &agg.Count, &agg.Income, &agg.Expense)
		if err != nil {
			return nil, err
		}
		aggregations = append(aggregations, &agg)
	}

	return aggregations, nil
}

// AuthRepository implementation

func (r *authRepo) CreateTenant(ctx context.Context, tenant *models.Tenant) error {
	query := `
		INSERT INTO tenants (id, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.Exec(ctx, query, tenant.ID, tenant.Name, tenant.CreatedAt, tenant.UpdatedAt)
	return err
}

func (r *authRepo) GetTenantByID(ctx context.Context, id uuid.UUID) (*models.Tenant, error) {
	query := `
		SELECT id, name, created_at, updated_at
		FROM tenants
		WHERE id = $1
	`
	var tenant models.Tenant
	err := r.db.QueryRow(ctx, query, id).Scan(
		&tenant.ID, &tenant.Name, &tenant.CreatedAt, &tenant.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("tenant not found")
		}
		return nil, err
	}
	return &tenant, nil
}

func (r *authRepo) CreateUser(ctx context.Context, user *models.User) error {
	// Если роли не указаны, устанавливаем по умолчанию ["user"]
	if user.Roles == nil || len(user.Roles) == 0 {
		user.Roles = []string{"user"}
	}
	
	query := `
		INSERT INTO users (id, tenant_id, email, password_hash, roles, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5::TEXT[], $6, $7)
	`
	_, err := r.db.Exec(ctx, query,
		user.ID, user.TenantID, user.Email, user.PasswordHash,
		user.Roles, user.CreatedAt, user.UpdatedAt,
	)
	return err
}

func (r *authRepo) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, tenant_id, email, password_hash, COALESCE(roles, ARRAY['user']::TEXT[]), created_at, updated_at
		FROM users
		WHERE email = $1
	`
	var user models.User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.TenantID, &user.Email, &user.PasswordHash,
		&user.Roles, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}
	// Если роли пустые, устанавливаем по умолчанию
	if len(user.Roles) == 0 {
		user.Roles = []string{"user"}
	}
	return &user, nil
}

func (r *authRepo) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, tenant_id, email, password_hash, COALESCE(roles, ARRAY['user']::TEXT[]), created_at, updated_at
		FROM users
		WHERE id = $1
	`
	var user models.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.TenantID, &user.Email, &user.PasswordHash,
		&user.Roles, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}
	// Если роли пустые, устанавливаем по умолчанию
	if len(user.Roles) == 0 {
		user.Roles = []string{"user"}
	}
	return &user, nil
}

func (r *authRepo) CreateRefreshToken(ctx context.Context, token *models.RefreshToken) error {
	query := `
		INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.Exec(ctx, query,
		token.ID, token.UserID, token.TokenHash, token.ExpiresAt, token.CreatedAt,
	)
	return err
}

func (r *authRepo) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {
	query := `
		SELECT id, user_id, token_hash, expires_at, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`
	var token models.RefreshToken
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(
		&token.ID, &token.UserID, &token.TokenHash, &token.ExpiresAt, &token.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("refresh token not found")
		}
		return nil, err
	}
	return &token, nil
}

func (r *authRepo) DeleteRefreshToken(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM refresh_tokens WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *authRepo) DeleteExpiredRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM refresh_tokens WHERE user_id = $1 AND expires_at < NOW()`
	_, err := r.db.Exec(ctx, query, userID)
	return err
}

func (r *authRepo) UpdateUserRoles(ctx context.Context, userID uuid.UUID, roles []string) error {
	query := `
		UPDATE users
		SET roles = $1::TEXT[], updated_at = NOW()
		WHERE id = $2
	`
	_, err := r.db.Exec(ctx, query, roles, userID)
	return err
}

// ProcessedEventRepository implementation

func (r *processedEventRepo) IsProcessed(ctx context.Context, eventID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM processed_events WHERE id = $1)`
	var exists bool
	err := r.db.QueryRow(ctx, query, eventID).Scan(&exists)
	return exists, err
}

func (r *processedEventRepo) MarkProcessed(ctx context.Context, eventID uuid.UUID, eventType string) error {
	query := `
		INSERT INTO processed_events (id, event_type, processed_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (id) DO NOTHING
	`
	_, err := r.db.Exec(ctx, query, eventID, eventType)
	return err
}

// DLQRepository implementation

func (r *dlqRepo) Add(ctx context.Context, event *models.DLQEvent) error {
	payloadJSON, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	query := `
		INSERT INTO dlq_events (
			id, original_event_id, topic, payload, error_message,
			retry_count, max_retries, created_at, tenant_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err = r.db.Exec(ctx, query,
		event.ID, event.OriginalEventID, event.Topic, payloadJSON,
		event.ErrorMessage, event.RetryCount, event.MaxRetries,
		event.CreatedAt, event.TenantID,
	)
	return err
}

func (r *dlqRepo) GetRetryable(ctx context.Context, limit int) ([]*models.DLQEvent, error) {
	query := `
		SELECT id, original_event_id, topic, payload, error_message,
			retry_count, max_retries, created_at, last_retry_at, tenant_id
		FROM dlq_events
		WHERE retry_count < max_retries
		ORDER BY created_at ASC
		LIMIT $1
	`
	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*models.DLQEvent
	for rows.Next() {
		var event models.DLQEvent
		var payloadJSON []byte
		var lastRetryAt sql.NullTime
		var tenantID pgtype.UUID

		err := rows.Scan(
			&event.ID, &event.OriginalEventID, &event.Topic, &payloadJSON,
			&event.ErrorMessage, &event.RetryCount, &event.MaxRetries,
			&event.CreatedAt, &lastRetryAt, &tenantID,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(payloadJSON, &event.Payload); err != nil {
			return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
		}

		if lastRetryAt.Valid {
			event.LastRetryAt = &lastRetryAt.Time
		}

		if tenantID.Valid {
			// Convert pgtype.UUID to uuid.UUID
			// pgtype.UUID.Bytes is [16]byte, convert to uuid.UUID
			parsedUUID, err := uuid.FromBytes(tenantID.Bytes[:])
			if err != nil {
				return nil, fmt.Errorf("failed to parse tenant_id UUID: %w", err)
			}
			event.TenantID = &parsedUUID
		}

		events = append(events, &event)
	}

	return events, rows.Err()
}

func (r *dlqRepo) MarkRetried(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE dlq_events
		SET retry_count = retry_count + 1,
			last_retry_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *dlqRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM dlq_events WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

