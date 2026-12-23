package tasks_transport_http

import (
	"fmt"
	"net/http"

	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	core_http_utils "github.com/Planshger/chronos-backend/internal/core/transport/http/utils"
)

func (h *TasksHTTPHandler) GetTasks(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	response := core_http_response.NewHTTPResponseHandler(core_logger.FromContext(ctx), rw)

	userID, err := core_http_utils.GetIntQueryParam(r, "userId")
	if err != nil {
		response.ErrorResponse(err, "failed to get userId query value")
		return
	}

	if userID == nil {
		response.ErrorResponse(
			fmt.Errorf("userId query parameter is required: %w", core_errors.ErrInvalidArgument),
			"failed to get userId query value",
		)
		return
	}

	tasks, err := h.tasksService.GetTasksByUserID(ctx, *userID)
	if err != nil {
		response.ErrorResponse(err, "failed to get tasks")
		return
	}

	response.JSONResponse(taskListsDTOFromDomains(tasks), http.StatusOK)
}
