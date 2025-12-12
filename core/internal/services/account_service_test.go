package services

import (
	"context"
	"core/internal/models"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// MockAccountRepository определен в transaction_service_test.go
// Используем его здесь

func TestAccountService_Create(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	bankID := uuid.New()

	mockAccountRepo := new(MockAccountRepository)

	service := NewAccountService(mockAccountRepo, logger)

	// Setup mocks
	account := &models.Account{
		TenantID:    tenantID,
		BankID:      bankID,
		AccountName: "Test Account",
		AccountType: "checking",
	}

	mockAccountRepo.On("Create", ctx, mock.AnythingOfType("*models.Account")).Return(nil)

	// Test
	err := service.Create(ctx, account)

	// Assertions
	require.NoError(t, err)

	mockAccountRepo.AssertExpectations(t)
}

func TestAccountService_List(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockAccountRepo := new(MockAccountRepository)

	service := NewAccountService(mockAccountRepo, logger)

	// Setup mocks
	accounts := []*models.Account{
		{
			ID:          uuid.New(),
			TenantID:    tenantID,
			AccountName: "Account 1",
		},
		{
			ID:          uuid.New(),
			TenantID:    tenantID,
			AccountName: "Account 2",
		},
	}

	mockAccountRepo.On("List", ctx, tenantID, 100, 0).Return(accounts, nil)

	// Test
	result, err := service.List(ctx, tenantID, 100, 0)

	// Assertions
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Account 1", result[0].AccountName)

	mockAccountRepo.AssertExpectations(t)
}

