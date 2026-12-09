package plans_service

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (s *PlansService) PatchPlan(ctx context.Context, id int, patch domain.PlanPatch) (domain.Plan, error) {
	if id < 1 {
		return domain.Plan{}, fmt.Errorf("plan id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	plan, err := s.plansRepository.GetPlan(ctx, id)
	if err != nil {
		return domain.Plan{}, fmt.Errorf("get plan: %w", err)
	}

	if err := patch.Apply(&plan); err != nil {
		return domain.Plan{}, fmt.Errorf("apply plan patch: %w", err)
	}

	patched, err := s.plansRepository.PatchPlan(ctx, id, plan, patch.Features.Set)
	if err != nil {
		return domain.Plan{}, fmt.Errorf("patch plan: %w", err)
	}

	return patched, nil
}
