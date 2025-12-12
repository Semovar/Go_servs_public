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

// MockGoalRepository уже объявлен в transaction_service_test.go

// Test Goals Service CRUD operations
// Цель: Управление целями (создание, получение, обновление, удаление)

func TestGoalService_Create(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockGoalRepository)
	service := NewGoalService(mockRepo, logger)

	req := &models.GoalCreate{
		Name:         "Vacation Fund",
		TargetAmount: 500000.0,
		StartDate:    time.Now(),
		EndDate:      time.Now().AddDate(1, 0, 0),
		InterestRate: floatPtr(5.0),
		Description:  stringPtr("Save for vacation"),
	}

	mockRepo.On("Create", ctx, mock.AnythingOfType("*models.Goal")).Return(nil).Run(func(args mock.Arguments) {
		goal := args.Get(1).(*models.Goal)
		assert.NotEqual(t, uuid.Nil, goal.ID)
		assert.Equal(t, tenantID, goal.TenantID)
		assert.Equal(t, req.Name, goal.Name)
		assert.Equal(t, req.TargetAmount, goal.TargetAmount)
		assert.Equal(t, 0.0, goal.CurrentBalance) // Should start at 0
	})

	goal, err := service.Create(ctx, tenantID, req)
	require.NoError(t, err)
	assert.NotNil(t, goal)
	assert.Equal(t, req.Name, goal.Name)
	mockRepo.AssertExpectations(t)
}

func TestGoalService_GetByID(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	goalID := uuid.New()

	mockRepo := new(MockGoalRepository)
	service := NewGoalService(mockRepo, logger)

	expectedGoal := &models.Goal{
		ID:            goalID,
		TenantID:      tenantID,
		Name:          "Test Goal",
		TargetAmount:  100000.0,
		CurrentBalance: 50000.0,
		StartDate:     time.Now(),
		EndDate:       time.Now().AddDate(1, 0, 0),
	}

	mockRepo.On("GetByID", ctx, tenantID, goalID).Return(expectedGoal, nil)

	goal, err := service.GetByID(ctx, tenantID, goalID)
	require.NoError(t, err)
	assert.Equal(t, expectedGoal.Name, goal.Name)
	assert.Equal(t, expectedGoal.TargetAmount, goal.TargetAmount)
	assert.Equal(t, expectedGoal.CurrentBalance, goal.CurrentBalance)
	mockRepo.AssertExpectations(t)
}

func TestGoalService_List(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()

	mockRepo := new(MockGoalRepository)
	service := NewGoalService(mockRepo, logger)

	expectedGoals := []*models.Goal{
		{
			ID:            uuid.New(),
			TenantID:      tenantID,
			Name:          "Goal 1",
			TargetAmount:  100000.0,
			CurrentBalance: 50000.0,
		},
		{
			ID:            uuid.New(),
			TenantID:      tenantID,
			Name:          "Goal 2",
			TargetAmount:  200000.0,
			CurrentBalance: 100000.0,
		},
	}

	mockRepo.On("List", ctx, tenantID).Return(expectedGoals, nil)

	goals, err := service.List(ctx, tenantID)
	require.NoError(t, err)
	assert.Len(t, goals, 2)
	assert.Equal(t, expectedGoals[0].Name, goals[0].Name)
	mockRepo.AssertExpectations(t)
}

func TestGoalService_Update(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	goalID := uuid.New()

	mockRepo := new(MockGoalRepository)
	service := NewGoalService(mockRepo, logger)

	goal := &models.Goal{
		ID:            goalID,
		TenantID:      tenantID,
		Name:          "Updated Goal",
		TargetAmount:  150000.0,
		CurrentBalance: 75000.0,
		Description:   stringPtr("Updated description"),
	}

	mockRepo.On("Update", ctx, tenantID, goalID, goal).Return(nil)

	err := service.Update(ctx, tenantID, goalID, goal)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestGoalService_Delete(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	goalID := uuid.New()

	mockRepo := new(MockGoalRepository)
	service := NewGoalService(mockRepo, logger)

	mockRepo.On("Delete", ctx, tenantID, goalID).Return(nil)

	err := service.Delete(ctx, tenantID, goalID)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestGoalService_GetContributions(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	tenantID := uuid.New()
	goalID := uuid.New()

	mockRepo := new(MockGoalRepository)
	service := NewGoalService(mockRepo, logger)

	expectedContributions := []*models.GoalContribution{
		{
			ID:               uuid.New(),
			TenantID:         tenantID,
			GoalID:           goalID,
			ContributionDate: time.Now().AddDate(0, -1, 0),
			ContributionAmount: 10000.0,
		},
		{
			ID:               uuid.New(),
			TenantID:         tenantID,
			GoalID:           goalID,
			ContributionDate: time.Now(),
			ContributionAmount: 5000.0,
		},
	}

	mockRepo.On("GetContributions", ctx, tenantID, goalID).Return(expectedContributions, nil)

	contributions, err := service.GetContributions(ctx, tenantID, goalID)
	require.NoError(t, err)
	assert.Len(t, contributions, 2)
	assert.Equal(t, expectedContributions[0].ContributionAmount, contributions[0].ContributionAmount)
	mockRepo.AssertExpectations(t)
}

// Helper functions (уже объявлены в investment_service_test.go)

