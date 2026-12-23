package tasks_transport_http

import (
	"net/http"

	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_request "github.com/Planshger/chronos-backend/internal/core/transport/http/request"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	core_http_utils "github.com/Planshger/chronos-backend/internal/core/transport/http/utils"
)

type ReplaceTasksResponse TaskListDTOResponse

func (h *TasksHTTPHandler) ReplaceTasks(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	response := core_http_response.NewHTTPResponseHandler(core_logger.FromContext(ctx), rw)

	id, err := core_http_utils.GetIntPathValue(r, "id")
	if err != nil {
		response.ErrorResponse(err, "failed to get task list id path value")
		return
	}

	var request TasksRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		response.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	tasks, err := h.tasksService.ReplaceTasks(ctx, id, taskListDomainFromRequest(request))
	if err != nil {
		response.ErrorResponse(err, "failed to replace tasks")
		return
	}

	response.JSONResponse(ReplaceTasksResponse(taskListDTOFromDomain(tasks)), http.StatusOK)
}
