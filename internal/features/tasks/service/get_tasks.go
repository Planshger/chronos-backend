package tasks_service

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (s *TasksService) GetTasksByUserID(ctx context.Context, userID int) ([]domain.TaskList, error) {
	if userID < 1 {
		return nil, fmt.Errorf("task user_id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	tasks, err := s.tasksRepository.GetTasksByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get tasks: %w", err)
	}

	return tasks, nil
}
