package tasks_transport_http

import (
	"context"
	"net/http"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_http_server "github.com/Planshger/chronos-backend/internal/core/transport/http/server"
)

type TasksHTTPHandler struct {
	tasksService TasksService
}

type TasksService interface {
	CreateTasks(ctx context.Context, tasks domain.TaskList) (domain.TaskList, error)
	GetTasksByUserID(ctx context.Context, userID int) ([]domain.TaskList, error)
	ReplaceTasks(ctx context.Context, id int, tasks domain.TaskList) (domain.TaskList, error)
}

func NewTasksHTTPHandler(tasksService TasksService) *TasksHTTPHandler {
	return &TasksHTTPHandler{tasksService: tasksService}
}

func (h *TasksHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/tasks",
			Handler: h.CreateTasks,
		},
		{
			Method:  http.MethodGet,
			Path:    "/tasks",
			Handler: h.GetTasks,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/tasks/{id}",
			Handler: h.ReplaceTasks,
		},
	}
}
