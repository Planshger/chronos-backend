package plans_service

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (s *PlansService) GetPlan(ctx context.Context, id int) (domain.Plan, error) {
	if id < 1 {
		return domain.Plan{}, fmt.Errorf("plan id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	plan, err := s.plansRepository.GetPlan(ctx, id)
	if err != nil {
		return domain.Plan{}, fmt.Errorf("get plan: %w", err)
	}

	return plan, nil
}
