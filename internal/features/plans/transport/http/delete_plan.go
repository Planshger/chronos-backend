package plans_transport_http

import (
	"net/http"

	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	core_http_utils "github.com/Planshger/chronos-backend/internal/core/transport/http/utils"
)

func (h *PlansHTTPHandler) DeletePlan(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	response := core_http_response.NewHTTPResponseHandler(core_logger.FromContext(ctx), rw)

	id, err := core_http_utils.GetIntPathValue(r, "id")

	if err != nil {
		response.ErrorResponse(err, "failed to get plan id path value")
		return
	}

	if err := h.plansService.DeletePlan(ctx, id); err != nil {
		response.ErrorResponse(err, "failed to delete plan")
		return
	}

	response.NoContentResponse()
}
