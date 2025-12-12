package services

import (
	"context"
	"core/internal/models"
	"core/internal/repository"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	CATEGORY_STATUS_ACTIVE   = "active"
	CATEGORY_STATUS_ARCHIVED = "archived"
)

type CategoryService struct {
	repo         repository.CategoryRepository
	supercategoryRepo repository.SupercategoryRepository
	logger       *zap.Logger
}

func NewCategoryService(
	repo repository.CategoryRepository,
	supercategoryRepo repository.SupercategoryRepository,
	logger *zap.Logger,
) *CategoryService {
	return &CategoryService{
		repo:              repo,
		supercategoryRepo: supercategoryRepo,
		logger:            logger,
	}
}

func (s *CategoryService) List(ctx context.Context, tenantID uuid.UUID) ([]*models.Category, error) {
	return s.repo.List(ctx, tenantID)
}

func (s *CategoryService) Create(ctx context.Context, category *models.Category) error {
	return s.repo.Create(ctx, category)
}

func (s *CategoryService) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Category, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

func (s *CategoryService) Update(ctx context.Context, tenantID, id uuid.UUID, category *models.Category) error {
	return s.repo.Update(ctx, tenantID, id, category)
}

func (s *CategoryService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.repo.Delete(ctx, tenantID, id)
}

func (s *CategoryService) ListSupercategories(ctx context.Context, tenantID uuid.UUID) ([]*models.Supercategory, error) {
	return s.supercategoryRepo.List(ctx, tenantID)
}

func (s *CategoryService) CreateSupercategory(ctx context.Context, supercategory *models.Supercategory) error {
	return s.supercategoryRepo.Create(ctx, supercategory)
}

func (s *CategoryService) GetSupercategoryByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Supercategory, error) {
	return s.supercategoryRepo.GetByID(ctx, tenantID, id)
}

func (s *CategoryService) UpdateSupercategory(ctx context.Context, tenantID, id uuid.UUID, supercategory *models.Supercategory) error {
	return s.supercategoryRepo.Update(ctx, tenantID, id, supercategory)
}

func (s *CategoryService) DeleteSupercategory(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.supercategoryRepo.Delete(ctx, tenantID, id)
}

