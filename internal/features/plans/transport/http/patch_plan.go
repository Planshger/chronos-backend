package plans_transport_http

import (
	"fmt"
	"net/http"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_request "github.com/Planshger/chronos-backend/internal/core/transport/http/request"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	core_http_types "github.com/Planshger/chronos-backend/internal/core/transport/http/types"
	core_http_utils "github.com/Planshger/chronos-backend/internal/core/transport/http/utils"
)

type PatchPlanRequest struct {
	Name         core_http_types.Nullable[string]   `json:"name"`
	Price        core_http_types.Nullable[float64]  `json:"price"`
	Description  core_http_types.Nullable[string]   `json:"description"`
	DurationDays core_http_types.Nullable[int]      `json:"duration_days"`
	Popular      core_http_types.Nullable[bool]     `json:"popular"`
	Active       core_http_types.Nullable[bool]     `json:"active"`
	Trial        core_http_types.Nullable[bool]     `json:"trial"`
	Features     core_http_types.Nullable[[]string] `json:"features"`
}

func (r *PatchPlanRequest) Validate() error {
	if r.Name.Set && r.Name.Value == nil {
		return fmt.Errorf("name cannot be NULL")
	}
	if r.Price.Set && r.Price.Value == nil {
		return fmt.Errorf("price cannot be NULL")
	}
	if r.Description.Set && r.Description.Value == nil {
		return fmt.Errorf("description cannot be NULL")
	}
	if r.DurationDays.Set && r.DurationDays.Value == nil {
		return fmt.Errorf("duration_days cannot be NULL")
	}
	if r.Popular.Set && r.Popular.Value == nil {
		return fmt.Errorf("popular cannot be NULL")
	}
	if r.Active.Set && r.Active.Value == nil {
		return fmt.Errorf("active cannot be NULL")
	}
	if r.Trial.Set && r.Trial.Value == nil {
		return fmt.Errorf("trial cannot be NULL")
	}
	if r.Features.Set && r.Features.Value == nil {
		return fmt.Errorf("features cannot be NULL")
	}
	return nil
}

type PatchPlanResponse PlanDTOResponse

func (h *PlansHTTPHandler) PatchPlan(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	response := core_http_response.NewHTTPResponseHandler(core_logger.FromContext(ctx), rw)

	id, err := core_http_utils.GetIntPathValue(r, "id")
	if err != nil {
		response.ErrorResponse(err, "failed to get plan id path value")
		return
	}

	var request PatchPlanRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		response.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	patch := domain.PlanPatch{
		Name:         request.Name.ToDomain(),
		Price:        request.Price.ToDomain(),
		Description:  request.Description.ToDomain(),
		DurationDays: request.DurationDays.ToDomain(),
		Popular:      request.Popular.ToDomain(),
		Active:       request.Active.ToDomain(),
		Trial:        request.Trial.ToDomain(),
		Features:     request.Features.ToDomain(),
	}

	plan, err := h.plansService.PatchPlan(ctx, id, patch)
	if err != nil {
		response.ErrorResponse(err, "failed to patch plan")
		return
	}

	response.JSONResponse(PatchPlanResponse(planDTOFromDomain(plan)), http.StatusOK)
}
