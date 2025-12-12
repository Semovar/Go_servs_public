package services

import (
	"context"
	"core/internal/repository"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ViewRefreshService управляет обновлением materialized views
type ViewRefreshService struct {
	repo   repository.ViewRefreshRepository
	logger *zap.Logger
}

// NewViewRefreshService создает новый сервис обновления views
func NewViewRefreshService(repo repository.ViewRefreshRepository, logger *zap.Logger) *ViewRefreshService {
	return &ViewRefreshService{
		repo:   repo,
		logger: logger,
	}
}

// RefreshAllViews обновляет все аналитические views
func (s *ViewRefreshService) RefreshAllViews(ctx context.Context) error {
	s.logger.Info("Refreshing all analytics views")
	start := time.Now()
	
	if err := s.repo.RefreshAllViews(ctx); err != nil {
		s.logger.Error("Failed to refresh all views", zap.Error(err))
		return fmt.Errorf("failed to refresh all views: %w", err)
	}
	
	duration := time.Since(start)
	s.logger.Info("Successfully refreshed all views", zap.Duration("duration", duration))
	return nil
}

// RefreshUserDailySummary обновляет user_daily_summary view
func (s *ViewRefreshService) RefreshUserDailySummary(ctx context.Context) error {
	s.logger.Info("Refreshing user_daily_summary view")
	start := time.Now()
	
	if err := s.repo.RefreshUserDailySummary(ctx); err != nil {
		s.logger.Error("Failed to refresh user_daily_summary", zap.Error(err))
		return fmt.Errorf("failed to refresh user_daily_summary: %w", err)
	}
	
	duration := time.Since(start)
	s.logger.Info("Successfully refreshed user_daily_summary", zap.Duration("duration", duration))
	return nil
}

// RefreshCategoryMonthlySummary обновляет category_monthly_summary view
func (s *ViewRefreshService) RefreshCategoryMonthlySummary(ctx context.Context) error {
	s.logger.Info("Refreshing category_monthly_summary view")
	start := time.Now()
	
	if err := s.repo.RefreshCategoryMonthlySummary(ctx); err != nil {
		s.logger.Error("Failed to refresh category_monthly_summary", zap.Error(err))
		return fmt.Errorf("failed to refresh category_monthly_summary: %w", err)
	}
	
	duration := time.Since(start)
	s.logger.Info("Successfully refreshed category_monthly_summary", zap.Duration("duration", duration))
	return nil
}

// RefreshViewsForUser обновляет views для конкретного пользователя (tenant)
func (s *ViewRefreshService) RefreshViewsForUser(ctx context.Context, tenantID uuid.UUID) error {
	s.logger.Info("Refreshing analytics views for user", zap.String("tenant_id", tenantID.String()))
	start := time.Now()
	
	if err := s.repo.RefreshViewsForUser(ctx, tenantID); err != nil {
		s.logger.Error("Failed to refresh views for user", zap.Error(err), zap.String("tenant_id", tenantID.String()))
		return fmt.Errorf("failed to refresh views for user: %w", err)
	}
	
	duration := time.Since(start)
	s.logger.Info("Successfully refreshed views for user", 
		zap.String("tenant_id", tenantID.String()),
		zap.Duration("duration", duration))
	return nil
}

// StartScheduledRefresh запускает периодическое обновление views (4 раза в сутки)
func (s *ViewRefreshService) StartScheduledRefresh(ctx context.Context) {
	// Обновляем каждые 6 часов (4 раза в сутки)
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	
	// Первое обновление сразу при запуске
	s.logger.Info("Starting scheduled view refresh (every 6 hours)")
	if err := s.RefreshAllViews(ctx); err != nil {
		s.logger.Error("Initial view refresh failed", zap.Error(err))
	}
	
	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Stopping scheduled view refresh")
			return
		case <-ticker.C:
			if err := s.RefreshAllViews(ctx); err != nil {
				s.logger.Error("Scheduled view refresh failed", zap.Error(err))
			}
		}
	}
}

