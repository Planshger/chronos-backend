package statistics_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

func (r *StatisticsRepository) GetStatisticsByUserID(
	ctx context.Context,
	userID int,
) ([]domain.UserStatistics, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, type, total_tasks, completed_tasks
		FROM chronos.statistics
		WHERE user_id = $1
		ORDER BY type
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("select user statistics: %w", err)
	}
	defer rows.Close()

	statistics := make([]domain.UserStatistics, 0, 2)
	for rows.Next() {
		var statistic domain.UserStatistics
		if err := rows.Scan(
			&statistic.ID,
			&statistic.UserID,
			&statistic.Type,
			&statistic.TotalTasks,
			&statistic.CompletedTasks,
		); err != nil {
			return nil, fmt.Errorf("scan user statistics: %w", err)
		}
		statistics = append(statistics, statistic)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user statistics: %w", err)
	}

	return statistics, nil
}
