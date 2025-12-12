package repository

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ViewRefreshRepository определяет интерфейс для обновления materialized views
type ViewRefreshRepository interface {
	RefreshAllViews(ctx context.Context) error
	RefreshUserDailySummary(ctx context.Context) error
	RefreshCategoryMonthlySummary(ctx context.Context) error
	RefreshViewsForUser(ctx context.Context, tenantID uuid.UUID) error
}

type viewRefreshRepo struct {
	db *pgxpool.Pool
}

func NewViewRefreshRepository(db *pgxpool.Pool) ViewRefreshRepository {
	return &viewRefreshRepo{db: db}
}

func (r *viewRefreshRepo) RefreshAllViews(ctx context.Context) error {
	_, err := r.db.Exec(ctx, "SELECT refresh_analytics_views()")
	return err
}

func (r *viewRefreshRepo) RefreshUserDailySummary(ctx context.Context) error {
	_, err := r.db.Exec(ctx, "SELECT refresh_user_daily_summary()")
	return err
}

func (r *viewRefreshRepo) RefreshCategoryMonthlySummary(ctx context.Context) error {
	_, err := r.db.Exec(ctx, "SELECT refresh_category_monthly_summary()")
	return err
}

func (r *viewRefreshRepo) RefreshViewsForUser(ctx context.Context, tenantID uuid.UUID) error {
	_, err := r.db.Exec(ctx, "SELECT refresh_analytics_views_for_user($1)", tenantID)
	return err
}

