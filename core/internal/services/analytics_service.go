package services

import (
	"context"
	"core/internal/models"
	"core/internal/repository"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AnalyticsService struct {
	repo   repository.AnalyticsRepository
	logger *zap.Logger
}

func NewAnalyticsService(repo repository.AnalyticsRepository, logger *zap.Logger) *AnalyticsService {
	return &AnalyticsService{
		repo:   repo,
		logger: logger,
	}
}

func (s *AnalyticsService) GetSummary(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) (*models.AnalyticsSummary, error) {
	fmt.Println("Getting analytics summary for tenant:", tenantID.String())
	result, _ := s.repo.GetSummary(ctx, tenantID, filter)
	return result, nil
}

func (s *AnalyticsService) GetCategoryAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.CategoryAggregation, error) {
	return s.repo.GetCategoryAggregation(ctx, tenantID, filter)
}

func (s *AnalyticsService) GetMonthlyTrends(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.MonthlyTrend, error) {
	return s.repo.GetMonthlyTrends(ctx, tenantID, filter)
}

func (s *AnalyticsService) GetTopCategories(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter, limit int, categoryType string) ([]*models.TopCategory, error) {
	return s.repo.GetTopCategories(ctx, tenantID, filter, limit, categoryType)
}

func (s *AnalyticsService) GetAccountAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.AccountAggregation, error) {
	return s.repo.GetAccountAggregation(ctx, tenantID, filter)
}

func (s *AnalyticsService) GetBankAggregation(ctx context.Context, tenantID uuid.UUID, filter models.AnalyticsFilter) ([]*models.BankAggregation, error) {
	return s.repo.GetBankAggregation(ctx, tenantID, filter)
}