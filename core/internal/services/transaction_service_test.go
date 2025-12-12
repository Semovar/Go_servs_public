package services

import (
	"context"
	"core/internal/events"
	"core/internal/models"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// MockTransactionRepository - мок для TransactionRepository
type MockTransactionRepository struct {
	mock.Mock
}

func (m *MockTransactionRepository) Create(ctx context.Context, tx *models.Transaction) error {
	args := m.Called(ctx, tx)
	return args.Error(0)
}

func (m *MockTransactionRepository) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Transaction, error) {
	args := m.Called(ctx, tenantID, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) GetByExternalID(ctx context.Context, tenantID uuid.UUID, externalID string) (*models.Transaction, error) {
	args := m.Called(ctx, tenantID, externalID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) List(ctx context.Context, tenantID uuid.UUID, filter models.TransactionFilter) ([]*models.Transaction, int, error) {
	args := m.Called(ctx, tenantID, filter)
	if args.Get(0) == nil {
		return nil, args.Int(1), args.Error(2)
	}
	return args.Get(0).([]*models.Transaction), args.Int(1), args.Error(2)
}

func (m *MockTransactionRepository) Update(ctx context.Context, tenantID, id uuid.UUID, patch models.TransactionPatch) (*models.Transaction, error) {
	args := m.Called(ctx, tenantID, id, patch)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	args := m.Called(ctx, tenantID, id)
	return args.Error(0)
}

func (m *MockTransactionRepository) CreateBatch(ctx context.Context, tenantID uuid.UUID, transactions []*models.Transaction) error {
	args := m.Called(ctx, tenantID, transactions)
	return args.Error(0)
}

// MockAccountRepository - мок для AccountRepository
type MockAccountRepository struct {
	mock.Mock
}

func (m *MockAccountRepository) Exists(ctx context.Context, tenantID, id uuid.UUID) (bool, error) {
	args := m.Called(ctx, tenantID, id)
	return args.Bool(0), args.Error(1)
}

func (m *MockAccountRepository) Create(ctx context.Context, account *models.Account) error {
	args := m.Called(ctx, account)
	return args.Error(0)
}

func (m *MockAccountRepository) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Account, error) {
	args := m.Called(ctx, tenantID, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Account), args.Error(1)
}

func (m *MockAccountRepository) List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*models.Account, error) {
	args := m.Called(ctx, tenantID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Account), args.Error(1)
}

func (m *MockAccountRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	args := m.Called(ctx, tenantID, id)
	return args.Error(0)
}

func (m *MockAccountRepository) Update(ctx context.Context, tenantID, id uuid.UUID, account *models.Account) error {
	args := m.Called(ctx, tenantID, id, account)
	return args.Error(0)
}

// MockGoalRepository - мок для GoalRepository
type MockGoalRepository struct {
	mock.Mock
}

func (m *MockGoalRepository) GetByAccountID(ctx context.Context, tenantID, accountID uuid.UUID) ([]*models.Goal, error) {
	args := m.Called(ctx, tenantID, accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Goal), args.Error(1)
}

func (m *MockGoalRepository) UpdateBalance(ctx context.Context, tenantID, goalID uuid.UUID, amount float64) error {
	args := m.Called(ctx, tenantID, goalID, amount)
	return args.Error(0)
}

func (m *MockGoalRepository) AddContribution(ctx context.Context, tenantID, goalID uuid.UUID, contribution models.GoalContribution) error {
	args := m.Called(ctx, tenantID, goalID, contribution)
	return args.Error(0)
}

func (m *MockGoalRepository) Create(ctx context.Context, goal *models.Goal) error {
	args := m.Called(ctx, goal)
	return args.Error(0)
}

func (m *MockGoalRepository) List(ctx context.Context, tenantID uuid.UUID) ([]*models.Goal, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Goal), args.Error(1)
}

func (m *MockGoalRepository) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Goal, error) {
	args := m.Called(ctx, tenantID, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Goal), args.Error(1)
}

func (m *MockGoalRepository) GetContributions(ctx context.Context, tenantID, goalID uuid.UUID) ([]*models.GoalContribution, error) {
	args := m.Called(ctx, tenantID, goalID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.GoalContribution), args.Error(1)
}

func (m *MockGoalRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	args := m.Called(ctx, tenantID, id)
	return args.Error(0)
}

func (m *MockGoalRepository) Update(ctx context.Context, tenantID, id uuid.UUID, goal *models.Goal) error {
	args := m.Called(ctx, tenantID, id, goal)
	return args.Error(0)
}

// MockBatchJobRepository - мок для BatchJobRepository
type MockBatchJobRepository struct {
	mock.Mock
}

func (m *MockBatchJobRepository) Create(ctx context.Context, job *models.BatchJob) error {
	args := m.Called(ctx, job)
	return args.Error(0)
}

func (m *MockBatchJobRepository) GetByClientRequestID(ctx context.Context, tenantID uuid.UUID, clientRequestID string) (*models.BatchJob, error) {
	args := m.Called(ctx, tenantID, clientRequestID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.BatchJob), args.Error(1)
}

func (m *MockBatchJobRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string, transactionCount int) error {
	args := m.Called(ctx, id, status, transactionCount)
	return args.Error(0)
}

// MockOutboxRepository - мок для OutboxRepository
type MockOutboxRepository struct {
	mock.Mock
}

func (m *MockOutboxRepository) Create(ctx context.Context, event *models.OutboxEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockOutboxRepository) GetUnsent(ctx context.Context, limit int) ([]*models.OutboxEvent, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.OutboxEvent), args.Error(1)
}

func (m *MockOutboxRepository) MarkSent(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockOutboxRepository) IncrementRetry(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockEventProducer - мок для EventProducer
type MockEventProducer struct {
	mock.Mock
}

func (m *MockEventProducer) SendMessage(ctx context.Context, topic string, key []byte, value []byte) error {
	args := m.Called(ctx, topic, key, value)
	return args.Error(0)
}

func (m *MockEventProducer) HealthCheck(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func TestTransactionService_Create(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()

	mockTxRepo := new(MockTransactionRepository)
	mockAccountRepo := new(MockAccountRepository)
	mockGoalRepo := new(MockGoalRepository)
	mockBatchJobRepo := new(MockBatchJobRepository)
	mockOutboxRepo := new(MockOutboxRepository)
	service := NewTransactionService(
		mockTxRepo,
		mockAccountRepo,
		mockGoalRepo,
		mockBatchJobRepo,
		mockOutboxRepo,
		&events.Producer{},
		logger,
	)

	// Setup mocks
	mockAccountRepo.On("Exists", ctx, tenantID, accountID).Return(true, nil)

	desc := "Test transaction"
	createdTx := &models.Transaction{
		ID:             uuid.New(),
		TenantID:       tenantID,
		AccountID:      accountID,
		Amount:         1000.50,
		TransactionDate: time.Now(),
		Description:    &desc,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	mockTxRepo.On("Create", ctx, mock.AnythingOfType("*models.Transaction")).Return(nil).Run(func(args mock.Arguments) {
		tx := args.Get(1).(*models.Transaction)
		tx.ID = createdTx.ID
		tx.CreatedAt = createdTx.CreatedAt
		tx.UpdatedAt = createdTx.UpdatedAt
	})
	mockGoalRepo.On("GetByAccountID", ctx, tenantID, accountID).Return([]*models.Goal{}, nil)
	mockOutboxRepo.On("Create", ctx, mock.AnythingOfType("*models.OutboxEvent")).Return(nil)

	// Test
	reqDesc := "Test transaction"
	req := &models.TransactionCreate{
		AccountID:      accountID,
		Amount:         1000.50,
		TransactionDate: time.Now(),
		Description:    &reqDesc,
	}

	result, err := service.Create(ctx, tenantID, req)

	// Assertions
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, accountID, result.AccountID)
	assert.Equal(t, 1000.50, result.Amount)

	mockAccountRepo.AssertExpectations(t)
	mockTxRepo.AssertExpectations(t)
	mockOutboxRepo.AssertExpectations(t)
}

func TestTransactionService_Create_AccountNotFound(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()

	mockTxRepo := new(MockTransactionRepository)
	mockAccountRepo := new(MockAccountRepository)
	mockGoalRepo := new(MockGoalRepository)
	mockBatchJobRepo := new(MockBatchJobRepository)
	mockOutboxRepo := new(MockOutboxRepository)

	service := NewTransactionService(
		mockTxRepo,
		mockAccountRepo,
		mockGoalRepo,
		mockBatchJobRepo,
		mockOutboxRepo,
		&events.Producer{},
		logger,
	)

	// Setup mocks - account does not exist
	mockAccountRepo.On("Exists", ctx, tenantID, accountID).Return(false, nil)

	// Test
	reqDesc := "Test transaction"
	req := &models.TransactionCreate{
		AccountID:      accountID,
		Amount:         1000.50,
		TransactionDate: time.Now(),
		Description:    &reqDesc,
	}

	_, err := service.Create(ctx, tenantID, req)

	// Assertions
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "account not found")

	mockAccountRepo.AssertExpectations(t)
	mockTxRepo.AssertNotCalled(t, "Create")
}

func TestTransactionService_Update(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	txID := uuid.New()
	categoryID := uuid.New()

	mockTxRepo := new(MockTransactionRepository)
	mockAccountRepo := new(MockAccountRepository)
	mockGoalRepo := new(MockGoalRepository)
	mockBatchJobRepo := new(MockBatchJobRepository)
	mockOutboxRepo := new(MockOutboxRepository)

	service := NewTransactionService(
		mockTxRepo,
		mockAccountRepo,
		mockGoalRepo,
		mockBatchJobRepo,
		mockOutboxRepo,
		&events.Producer{},
		logger,
	)

	// Setup existing transaction
	existingTx := &models.Transaction{
		ID:             txID,
		TenantID:       tenantID,
		CategoryID:     nil,
		PredictedCategoryID: &categoryID,
	}

	updatedTx := &models.Transaction{
		ID:             txID,
		TenantID:       tenantID,
		CategoryID:     &categoryID,
		PredictedCategoryID: &categoryID,
	}

	mockTxRepo.On("GetByID", ctx, tenantID, txID).Return(existingTx, nil)
	mockTxRepo.On("Update", ctx, tenantID, txID, mock.AnythingOfType("models.TransactionPatch")).Return(updatedTx, nil)
	mockOutboxRepo.On("Create", ctx, mock.AnythingOfType("*models.OutboxEvent")).Return(nil).Times(2) // retrain + update events

	// Test - confirm predicted category
	patch := &models.TransactionPatch{
		Confirmed: boolPtr(true),
	}

	result, err := service.Update(ctx, tenantID, txID, patch)

	// Assertions
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotNil(t, result.CategoryID)
	assert.Equal(t, categoryID, *result.CategoryID)

	mockTxRepo.AssertExpectations(t)
	mockOutboxRepo.AssertExpectations(t)
}



