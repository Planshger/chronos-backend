package plans_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *PlansRepository) CreatePlan(ctx context.Context, plan domain.Plan) (domain.Plan, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	if plan.Features == nil {
		plan.Features = []string{}
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Plan{}, fmt.Errorf("begin create plan transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO chronos.plans (name, price, description, duration_days, popular, active, trial)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, version, created_at, updated_at
	`
	err = tx.QueryRow(
		ctx,
		query,
		plan.Name,
		plan.Price,
		plan.Description,
		plan.DurationDays,
		plan.Popular,
		plan.Active,
		plan.Trial,
	).Scan(
		&plan.ID,
		&plan.Version,
		&plan.CreatedAt,
		&plan.UpdatedAt,
	)

	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23505" {
			return domain.Plan{}, fmt.Errorf("plan with this name already exists: %w", core_errors.ErrConflict)
		}
		return domain.Plan{}, fmt.Errorf("insert plan: %w", err)
	}

	for position, text := range plan.Features {
		if _, err := tx.Exec(
			ctx,
			`INSERT INTO chronos.plan_features (plan_id, position, text) VALUES ($1, $2, $3)`,
			plan.ID, int16(position), text,
		); err != nil {
			return domain.Plan{}, fmt.Errorf("insert plan feature: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Plan{}, fmt.Errorf("commit create plan transaction: %w", err)
	}

	return plan, nil
}
