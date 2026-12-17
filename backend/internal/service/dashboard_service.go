package service

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"inventory-campakamulya/backend/internal/models"
	"inventory-campakamulya/backend/internal/repository"
	"inventory-campakamulya/backend/pkg/apperror"
)

type DashboardService struct {
	pool          *pgxpool.Pool
	dashboardRepo *repository.DashboardRepository
}

func NewDashboardService(pool *pgxpool.Pool, dashboardRepo *repository.DashboardRepository) *DashboardService {
	return &DashboardService{
		pool:          pool,
		dashboardRepo: dashboardRepo,
	}
}

func (s *DashboardService) GetSummary(ctx context.Context) (*models.DashboardSummary, error) {
	summary, err := s.dashboardRepo.GetSummary(ctx, s.pool)
	if err != nil {
		return nil, apperror.Internal("Gagal memuat ringkasan dashboard.", err)
	}
	return summary, nil
}
