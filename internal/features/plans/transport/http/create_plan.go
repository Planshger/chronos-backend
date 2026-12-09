package plans_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_request "github.com/Planshger/chronos-backend/internal/core/transport/http/request"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	plans_service "github.com/Planshger/chronos-backend/internal/features/plans/service"
)

type CreatePlanRequest struct {
	Name         string   `json:"name"`
	Price        *float64 `json:"price"`
	Description  string   `json:"description"`
	DurationDays *int     `json:"duration_days"`
	Popular      bool     `json:"popular"`
	Active       bool     `json:"active"`
	Trial        bool     `json:"trial"`
	Features     []string `json:"features"`
}

func (r *CreatePlanRequest) Validate() error {
	if r.Price == nil {
		return fmt.Errorf("price is required")
	}
	if r.DurationDays == nil {
		return fmt.Errorf("duration_days is required")
	}
	return nil
}

type CreatePlanResponse PlanDTOResponse

func (h *PlansHTTPHandler) CreatePlan(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	response := core_http_response.NewHTTPResponseHandler(core_logger.FromContext(ctx), rw)

	var request CreatePlanRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		response.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	plan, err := h.plansService.CreatePlan(ctx, plans_service.CreatePlanCommand{
		Name:         request.Name,
		Price:        *request.Price,
		Description:  request.Description,
		DurationDays: *request.DurationDays,
		Popular:      request.Popular,
		Active:       request.Active,
		Trial:        request.Trial,
		Features:     request.Features,
	})

	if err != nil {
		response.ErrorResponse(err, "failed to create plan")
		return
	}

	response.JSONResponse(CreatePlanResponse(planDTOFromDomain(plan)), http.StatusCreated)
}
