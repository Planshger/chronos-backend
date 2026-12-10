package plans_service

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

func (s *PlansService) GetPlans(ctx context.Context) ([]domain.Plan, error) {
	plans, err := s.plansRepository.GetPlans(ctx)
	if err != nil {
		return nil, fmt.Errorf("get plans from repository: %w", err)
	}

	return plans, nil
}
