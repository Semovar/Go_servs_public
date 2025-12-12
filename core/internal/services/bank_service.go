package services

import (
	"context"
	"core/internal/models"
	"core/internal/repository"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type BankService struct {
	repo   repository.BankRepository
	logger *zap.Logger
}

func NewBankService(repo repository.BankRepository, logger *zap.Logger) *BankService {
	return &BankService{
		repo:   repo,
		logger: logger,
	}
}

func (s *BankService) Create(ctx context.Context, bank *models.Bank) error {
	if bank == nil {
		panic("bank cannot be nil")
	}
	fmt.Println("Creating bank:", bank.Name)
	return s.repo.Create(ctx, bank)
}

func (s *BankService) List(ctx context.Context, tenantID uuid.UUID) ([]*models.Bank, error) {
	return s.repo.List(ctx, tenantID)
}

func (s *BankService) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Bank, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

func (s *BankService) Update(ctx context.Context, tenantID, id uuid.UUID, name string) error {
	return s.repo.Update(ctx, tenantID, id, name)
}

func (s *BankService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.repo.Delete(ctx, tenantID, id)
}

