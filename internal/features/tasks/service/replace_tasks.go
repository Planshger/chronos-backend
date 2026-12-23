package tasks_service

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (s *TasksService) ReplaceTasks(ctx context.Context, id int, tasks domain.TaskList) (domain.TaskList, error) {
	if id < 1 {
		return domain.TaskList{}, fmt.Errorf("task list id must be positive: %w", core_errors.ErrInvalidArgument)
	}
	if err := tasks.Validate(); err != nil {
		return domain.TaskList{}, fmt.Errorf("validate tasks: %w", err)
	}

	updated, err := s.tasksRepository.ReplaceTasks(ctx, id, tasks)
	if err != nil {
		return domain.TaskList{}, fmt.Errorf("replace tasks: %w", err)
	}

	return updated, nil
}
