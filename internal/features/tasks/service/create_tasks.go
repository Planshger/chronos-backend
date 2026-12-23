package tasks_service

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

func (s *TasksService) CreateTasks(ctx context.Context, tasks domain.TaskList) (domain.TaskList, error) {
	if err := tasks.Validate(); err != nil {
		return domain.TaskList{}, fmt.Errorf("validate tasks: %w", err)
	}

	created, err := s.tasksRepository.CreateTasks(ctx, tasks)
	if err != nil {
		return domain.TaskList{}, fmt.Errorf("create tasks: %w", err)
	}

	return created, nil
}
