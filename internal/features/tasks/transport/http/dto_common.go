package tasks_transport_http

import (
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

type TaskDTOResponse struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Type        string     `json:"type"`
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

type TaskListDTOResponse struct {
	ID     int                          `json:"id"`
	UserID int                          `json:"userId"`
	Tasks  map[string][]TaskDTOResponse `json:"tasks"`
}

type TaskItemRequest struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Completed   *bool  `json:"completed"`
}

type TasksRequest struct {
	UserID int                          `json:"userId"`
	Tasks  map[string][]TaskItemRequest `json:"tasks"`
}

func (r TasksRequest) Validate() error {
	if err := taskListDomainFromRequest(r).Validate(); err != nil {
		return err
	}
	return nil
}

func taskListDomainFromRequest(request TasksRequest) domain.TaskList {
	tasks := make(map[string][]domain.TaskItem, len(request.Tasks))
	for date, dayTasks := range request.Tasks {
		tasks[date] = make([]domain.TaskItem, len(dayTasks))
		for i, task := range dayTasks {
			completed := task.Completed != nil && *task.Completed
			tasks[date][i] = domain.TaskItem{
				ID:                task.ID,
				Title:             task.Title,
				Description:       task.Description,
				Type:              task.Type,
				Completed:         completed,
				CompletedProvided: task.Completed != nil,
			}
		}
	}

	return domain.TaskList{UserID: request.UserID, Tasks: tasks}
}

func taskListDTOFromDomain(taskList domain.TaskList) TaskListDTOResponse {
	tasks := make(map[string][]TaskDTOResponse, len(taskList.Tasks))
	for date, dayTasks := range taskList.Tasks {
		tasks[date] = make([]TaskDTOResponse, len(dayTasks))
		for i, task := range dayTasks {
			tasks[date][i] = TaskDTOResponse{
				ID:          task.ID,
				Title:       task.Title,
				Description: task.Description,
				Type:        task.Type,
				Completed:   task.Completed,
				CreatedAt:   task.CreatedAt,
				CompletedAt: task.CompletedAt,
			}
		}
	}

	return TaskListDTOResponse{
		ID:     taskList.ID,
		UserID: taskList.UserID,
		Tasks:  tasks,
	}
}

func taskListsDTOFromDomains(taskLists []domain.TaskList) []TaskListDTOResponse {
	result := make([]TaskListDTOResponse, len(taskLists))
	for i, taskList := range taskLists {
		result[i] = taskListDTOFromDomain(taskList)
	}
	return result
}
