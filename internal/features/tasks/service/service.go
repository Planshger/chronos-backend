package tasks_service

import (
	"context"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

type TasksService struct {
	tasksRepository TasksRepository
}

type TasksRepository interface {
	CreateTasks(ctx context.Context, tasks domain.TaskList) (domain.TaskList, error)
	GetTasksByUserID(ctx context.Context, userID int) ([]domain.TaskList, error)
	ReplaceTasks(ctx context.Context, id int, tasks domain.TaskList) (domain.TaskList, error)
}

func NewTasksService(tasksRepository TasksRepository) *TasksService {
	return &TasksService{tasksRepository: tasksRepository}
}
