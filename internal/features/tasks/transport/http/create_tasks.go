package tasks_transport_http

import (
	"net/http"

	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_request "github.com/Planshger/chronos-backend/internal/core/transport/http/request"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
)

type CreateTasksResponse TaskListDTOResponse

func (h *TasksHTTPHandler) CreateTasks(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	response := core_http_response.NewHTTPResponseHandler(core_logger.FromContext(ctx), rw)

	var request TasksRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		response.ErrorResponse(err, "failed to decode and validate HTTP request")

		return
	}

	tasks, err := h.tasksService.CreateTasks(ctx, taskListDomainFromRequest(request))
	if err != nil {
		response.ErrorResponse(err, "failed to create tasks")

		return
	}

	response.JSONResponse(CreateTasksResponse(taskListDTOFromDomain(tasks)), http.StatusCreated)
}
