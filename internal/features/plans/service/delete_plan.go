package plans_service

import (
	"context"
	"fmt"

	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (s *PlansService) DeletePlan(ctx context.Context, id int) error {
	if id < 1 {
		return fmt.Errorf("plan id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	if err := s.plansRepository.DeletePlan(ctx, id); err != nil {
		return fmt.Errorf("delete plan: %w", err)
	}

	return nil
}
