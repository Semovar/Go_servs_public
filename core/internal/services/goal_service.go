package services

import (
	"context"
	"core/internal/models"
	"core/internal/repository"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

var defaultInterestRate = 0.0
var maxGoalAmount = 1000000.0

type GoalService struct {
	repo   repository.GoalRepository
	logger *zap.Logger
}

func NewGoalService(repo repository.GoalRepository, logger *zap.Logger) *GoalService {
	return &GoalService{
		repo:   repo,
		logger: logger,
	}
}

func (s *GoalService) Create(ctx context.Context, tenantID uuid.UUID, req *models.GoalCreate) (*models.Goal, error) {
	if req == nil {
		panic("req cannot be nil")
	}
	
	interestRate := req.InterestRate
	if interestRate == nil {
		interestRate = &defaultInterestRate
	}
	
	goal := &models.Goal{
		ID:            uuid.New(),
		TenantID:      tenantID,
		Name:          req.Name,
		TargetAmount:  req.TargetAmount,
		StartDate:     req.StartDate,
		EndDate:       req.EndDate,
		CurrentBalance: 0.0,
		AccountID:     req.AccountID,
		InterestRate:  interestRate,
		Description:   req.Description,
	}

	if err := s.repo.Create(ctx, goal); err != nil {
		return nil, fmt.Errorf("failed to create goal: %w", err)
	}

	return goal, nil
}

func (s *GoalService) List(ctx context.Context, tenantID uuid.UUID) ([]*models.Goal, error) {
	return s.repo.List(ctx, tenantID)
}

func (s *GoalService) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Goal, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

func (s *GoalService) Update(ctx context.Context, tenantID, id uuid.UUID, goal *models.Goal) error {
	return s.repo.Update(ctx, tenantID, id, goal)
}

func (s *GoalService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.repo.Delete(ctx, tenantID, id)
}

func (s *GoalService) GetContributions(ctx context.Context, tenantID, goalID uuid.UUID) ([]*models.GoalContribution, error) {
	return s.repo.GetContributions(ctx, tenantID, goalID)
}

