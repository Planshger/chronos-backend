package statistics_service

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (s *StatisticsService) GetStatisticsByUserID(
	ctx context.Context,
	userID int,
) ([]domain.UserStatistics, error) {
	if userID < 1 {
		return nil, fmt.Errorf("statistics user_id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	statistics, err := s.statisticsRepository.GetStatisticsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get statistics: %w", err)
	}

	return statistics, nil
}
