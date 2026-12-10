package plans_transport_http

import (
	"net/http"

	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
)

func (h *PlansHTTPHandler) GetPlans(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	response := core_http_response.NewHTTPResponseHandler(core_logger.FromContext(ctx), rw)

	plans, err := h.plansService.GetPlans(ctx)
	if err != nil {
		response.ErrorResponse(err, "failed to get plans")
		return
	}

	response.JSONResponse(plansDTOFromDomains(plans), http.StatusOK)
}
