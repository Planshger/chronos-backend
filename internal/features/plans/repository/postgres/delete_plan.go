package plans_postgres_repository

import (
	"context"
	"fmt"

	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (r *PlansRepository) DeletePlan(ctx context.Context, id int) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tag, err := r.pool.Exec(ctx, `DELETE FROM chronos.plans WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete plan: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("plan with id=%d: %w", id, core_errors.ErrNotFound)
	}

	return nil
}
