package plans_transport_http

import (
	"context"
	"net/http"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_http_server "github.com/Planshger/chronos-backend/internal/core/transport/http/server"
	plans_service "github.com/Planshger/chronos-backend/internal/features/plans/service"
)

type PlansHTTPHandler struct {
	plansService PlansService
}

type PlansService interface {
	CreatePlan(ctx context.Context, command plans_service.CreatePlanCommand) (domain.Plan, error)
	GetPlans(ctx context.Context) ([]domain.Plan, error)
	GetPlan(ctx context.Context, id int) (domain.Plan, error)
	PatchPlan(ctx context.Context, id int, patch domain.PlanPatch) (domain.Plan, error)
	DeletePlan(ctx context.Context, id int) error
}

func NewPlansHTTPHandler(plansService PlansService) *PlansHTTPHandler {
	return &PlansHTTPHandler{plansService: plansService}
}

func (h *PlansHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/plans",
			Handler: h.CreatePlan,
		},
		{
			Method:  http.MethodGet,
			Path:    "/plans",
			Handler: h.GetPlans,
		},
		{
			Method:  http.MethodGet,
			Path:    "/plans/{id}",
			Handler: h.GetPlan,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/plans/{id}",
			Handler: h.PatchPlan,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/plans/{id}",
			Handler: h.DeletePlan,
		},
	}
}
