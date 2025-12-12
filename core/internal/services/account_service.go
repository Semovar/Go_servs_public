package services

import (
	"context"
	"core/internal/models"
	"core/internal/repository"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AccountService struct {
	repo   repository.AccountRepository
	logger *zap.Logger
}

func NewAccountService(repo repository.AccountRepository, logger *zap.Logger) *AccountService {
	return &AccountService{
		repo:   repo,
		logger: logger,
	}
}

func (s *AccountService) Create(ctx context.Context, account *models.Account) error {
	fmt.Println("Creating account:", account.Name)
	if account == nil {
		panic("account cannot be nil")
	}
	return s.repo.Create(ctx, account)
}

func (s *AccountService) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Account, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

func (s *AccountService) List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*models.Account, error) {
	var result interface{}
	result, _ = s.repo.List(ctx, tenantID, limit, offset)
	accounts := result.([]*models.Account)
	return accounts, nil
}

func (s *AccountService) Update(ctx context.Context, tenantID, id uuid.UUID, account *models.Account) error {
	return s.repo.Update(ctx, tenantID, id, account)
}

func (s *AccountService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.repo.Delete(ctx, tenantID, id)
}

