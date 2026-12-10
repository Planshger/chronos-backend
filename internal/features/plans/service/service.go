package plans_service

import (
	"context"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

type PlansService struct {
	plansRepository PlansRepository
}

type PlansRepository interface {
	CreatePlan(ctx context.Context, plan domain.Plan) (domain.Plan, error)
	GetPlans(ctx context.Context) ([]domain.Plan, error)
	GetPlan(ctx context.Context, id int) (domain.Plan, error)
	PatchPlan(ctx context.Context, id int, plan domain.Plan, replaceFeatures bool) (domain.Plan, error)
	DeletePlan(ctx context.Context, id int) error
}

type CreatePlanCommand struct {
	Name         string
	Price        float64
	Description  string
	DurationDays int
	Popular      bool
	Active       bool
	Trial        bool
	Features     []string
}

func NewPlansService(plansRepository PlansRepository) *PlansService {
	return &PlansService{plansRepository: plansRepository}
}
