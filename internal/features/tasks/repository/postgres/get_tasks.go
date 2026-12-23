package tasks_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	"github.com/jackc/pgx/v5"
)

func (r *TasksRepository) GetTasksByUserID(ctx context.Context, userID int) ([]domain.TaskList, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var taskListID int
	err := r.pool.QueryRow(ctx, `
		SELECT task_list_id
		FROM chronos.task
		WHERE user_id = $1 AND is_list_marker
	`, userID).Scan(&taskListID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []domain.TaskList{}, nil
		}
		return nil, fmt.Errorf("select task list id: %w", err)
	}

	tasks, err := loadTaskList(ctx, r.pool, taskListID)
	if err != nil {
		return nil, fmt.Errorf("load task list: %w", err)
	}

	return []domain.TaskList{tasks}, nil
}
