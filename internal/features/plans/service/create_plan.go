package plans_service

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

func (s *PlansService) CreatePlan(ctx context.Context, command CreatePlanCommand) (domain.Plan, error) {
	plan := domain.NewPlanUninitialized(
		command.Name,
		command.Price,
		command.Description,
		command.DurationDays,
		command.Popular,
		command.Active,
		command.Trial,
		command.Features,
	)
	if err := plan.Validate(); err != nil {
		return domain.Plan{}, fmt.Errorf("validate plan: %w", err)
	}

	created, err := s.plansRepository.CreatePlan(ctx, plan)
	if err != nil {
		return domain.Plan{}, fmt.Errorf("create plan: %w", err)
	}

	return created, nil
}
