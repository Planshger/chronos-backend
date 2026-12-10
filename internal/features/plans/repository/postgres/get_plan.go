package plans_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *PlansRepository) GetPlan(ctx context.Context, id int) (domain.Plan, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	plan, err := scanPlan(r.pool.QueryRow(ctx, planSelect+` WHERE p.id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Plan{}, fmt.Errorf("plan with id=%d: %w", id, core_errors.ErrNotFound)
		}
		return domain.Plan{}, fmt.Errorf("select plan: %w", err)
	}

	return plan, nil
}
