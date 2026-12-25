package statistics_service

import (
	"context"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

type StatisticsService struct {
	statisticsRepository StatisticsRepository
}

type StatisticsRepository interface {
	GetStatisticsByUserID(ctx context.Context, userID int) ([]domain.UserStatistics, error)
}

func NewStatisticsService(statisticsRepository StatisticsRepository) *StatisticsService {
	return &StatisticsService{statisticsRepository: statisticsRepository}
}
