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

// MockTransactionRepo - мок для тестирования сервисов
type MockTransactionRepo struct {
	transactions map[uuid.UUID]*models.Transaction
	tenantIDs    map[uuid.UUID]uuid.UUID
}

func NewMockTransactionRepo() *MockTransactionRepo {
	return &MockTransactionRepo{
		transactions: make(map[uuid.UUID]*models.Transaction),
		tenantIDs:    make(map[uuid.UUID]uuid.UUID),
	}
}

func (m *MockTransactionRepo) Create(ctx context.Context, tenantID uuid.UUID, tx *models.Transaction) (*models.Transaction, error) {
	if tx.ID == (uuid.UUID{}) {
		tx.ID = uuid.New()
	}
	tx.TenantID = tenantID
	tx.CreatedAt = time.Now()
	tx.UpdatedAt = time.Now()
	m.transactions[tx.ID] = tx
	m.tenantIDs[tx.ID] = tenantID
	return tx, nil
}

func (m *MockTransactionRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Transaction, error) {
	tx, exists := m.transactions[id]
	if !exists {
		return nil, ErrNotFound
	}
	if tx.TenantID != tenantID {
		return nil, ErrNotFound
	}
	return tx, nil
}

func (m *MockTransactionRepo) GetByExternalID(ctx context.Context, tenantID uuid.UUID, externalID string) (*models.Transaction, error) {
	for _, tx := range m.transactions {
		if tx.TenantID == tenantID && tx.ExternalID != nil && *tx.ExternalID == externalID {
			return tx, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MockTransactionRepo) List(ctx context.Context, tenantID uuid.UUID, filter models.TransactionFilter) ([]*models.Transaction, error) {
	var results []*models.Transaction
	for _, tx := range m.transactions {
		if tx.TenantID != tenantID {
			continue
		}
		if filter.AccountID != nil && tx.AccountID != *filter.AccountID {
			continue
		}
		if filter.From != nil && tx.TransactionDate.Before(*filter.From) {
			continue
		}
		if filter.To != nil && tx.TransactionDate.After(*filter.To) {
			continue
		}
		results = append(results, tx)
	}
	return results, nil
}

func (m *MockTransactionRepo) Update(ctx context.Context, tenantID, id uuid.UUID, patch models.TransactionPatch) (*models.Transaction, error) {
	tx, err := m.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if patch.Description != nil {
		tx.Description = patch.Description
	}
	if patch.CategoryID != nil {
		tx.CategoryID = patch.CategoryID
	}
	if patch.PredictedCategoryID != nil {
		tx.PredictedCategoryID = patch.PredictedCategoryID
	}
	if patch.PredictedConfidence != nil {
		tx.PredictedConfidence = patch.PredictedConfidence
	}
	tx.UpdatedAt = time.Now()
	m.transactions[id] = tx
	return tx, nil
}

func (m *MockTransactionRepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	tx, err := m.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}
	delete(m.transactions, tx.ID)
	delete(m.tenantIDs, tx.ID)
	return nil
}

func (m *MockTransactionRepo) CreateBatch(ctx context.Context, tenantID uuid.UUID, transactions []*models.Transaction) ([]*models.Transaction, error) {
	var results []*models.Transaction
	for _, tx := range transactions {
		created, err := m.Create(ctx, tenantID, tx)
		if err != nil {
			return nil, err
		}
		results = append(results, created)
	}
	return results, nil
}

// Test helper functions
func TestMockTransactionRepo_Create(t *testing.T) {
	repo := NewMockTransactionRepo()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()

	desc := "Test transaction"
	tx := &models.Transaction{
		AccountID:      accountID,
		Amount:         1000.50,
		TransactionDate: time.Now(),
		Description:    &desc,
	}

	created, err := repo.Create(ctx, tenantID, tx)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, created.ID)
	assert.Equal(t, tenantID, created.TenantID)
	assert.Equal(t, accountID, created.AccountID)
	assert.Equal(t, 1000.50, created.Amount)
}

func TestMockTransactionRepo_GetByID(t *testing.T) {
	repo := NewMockTransactionRepo()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()

	desc := "Test transaction"
	tx := &models.Transaction{
		AccountID:      accountID,
		Amount:         1000.50,
		TransactionDate: time.Now(),
		Description:    &desc,
	}

	created, err := repo.Create(ctx, tenantID, tx)
	require.NoError(t, err)

	// Test successful get
	retrieved, err := repo.GetByID(ctx, tenantID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, retrieved.ID)
	assert.Equal(t, created.Description, retrieved.Description)

	// Test not found
	_, err = repo.GetByID(ctx, tenantID, uuid.New())
	assert.Error(t, err)
	assert.Equal(t, ErrNotFound, err)

	// Test wrong tenant
	wrongTenantID := uuid.New()
	_, err = repo.GetByID(ctx, wrongTenantID, created.ID)
	assert.Error(t, err)
}

func TestMockTransactionRepo_Update(t *testing.T) {
	repo := NewMockTransactionRepo()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()
	categoryID := uuid.New()

	desc := "Original description"
	tx := &models.Transaction{
		AccountID:      accountID,
		Amount:         1000.50,
		TransactionDate: time.Now(),
		Description:    &desc,
	}

	created, err := repo.Create(ctx, tenantID, tx)
	require.NoError(t, err)

	// Update description and category
	patch := models.TransactionPatch{
		Description: stringPtr("Updated description"),
		CategoryID:  &categoryID,
	}

	updated, err := repo.Update(ctx, tenantID, created.ID, patch)
	require.NoError(t, err)
	assert.NotNil(t, updated.Description)
	assert.Equal(t, "Updated description", *updated.Description)
	assert.NotNil(t, updated.CategoryID)
	assert.Equal(t, categoryID, *updated.CategoryID)
}

func TestMockTransactionRepo_Delete(t *testing.T) {
	repo := NewMockTransactionRepo()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()

	desc := "Test transaction"
	tx := &models.Transaction{
		AccountID:      accountID,
		Amount:         1000.50,
		TransactionDate: time.Now(),
		Description:    &desc,
	}

	created, err := repo.Create(ctx, tenantID, tx)
	require.NoError(t, err)

	// Delete transaction
	err = repo.Delete(ctx, tenantID, created.ID)
	require.NoError(t, err)

	// Verify deletion
	_, err = repo.GetByID(ctx, tenantID, created.ID)
	assert.Error(t, err)
	assert.Equal(t, ErrNotFound, err)
}

func TestMockTransactionRepo_List(t *testing.T) {
	repo := NewMockTransactionRepo()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()
	categoryID := uuid.New()

	// Create multiple transactions
	for i := 0; i < 5; i++ {
		desc := "Transaction " + string(rune(i))
		tx := &models.Transaction{
			AccountID:      accountID,
			Amount:         float64(i * 100),
			TransactionDate: time.Now().AddDate(0, 0, -i),
			Description:    &desc,
		}
		if i%2 == 0 {
			tx.CategoryID = &categoryID
		}
		_, err := repo.Create(ctx, tenantID, tx)
		require.NoError(t, err)
	}

	// List all transactions
	transactions, err := repo.List(ctx, tenantID, models.TransactionFilter{})
	require.NoError(t, err)
	assert.Len(t, transactions, 5)

	// Filter by account
	filter := models.TransactionFilter{
		AccountID: &accountID,
	}
	transactions, err = repo.List(ctx, tenantID, filter)
	require.NoError(t, err)
	assert.Len(t, transactions, 5) // All transactions belong to the same account
}

func stringPtr(s string) *string {
	return &s
}

// ErrNotFound - ошибка для тестов
var ErrNotFound = &NotFoundError{}

type NotFoundError struct{}

func (e *NotFoundError) Error() string {
	return "not found"
}

