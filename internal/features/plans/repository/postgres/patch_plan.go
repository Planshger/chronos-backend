package plans_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *PlansRepository) PatchPlan(
	ctx context.Context,
	id int,
	plan domain.Plan,
	replaceFeatures bool,
) (domain.Plan, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Plan{}, fmt.Errorf("begin patch plan transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		UPDATE chronos.plans
		SET name = $1, price = $2, description = $3, duration_days = $4,
		    popular = $5, active = $6, trial = $7,
		    version = version + 1, updated_at = now()
		WHERE id = $8 AND version = $9
		RETURNING id, version, created_at, updated_at
	`
	err = tx.QueryRow(
		ctx, query, plan.Name, plan.Price, plan.Description, plan.DurationDays,
		plan.Popular, plan.Active, plan.Trial, id, plan.Version,
	).Scan(&plan.ID, &plan.Version, &plan.CreatedAt, &plan.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Plan{}, fmt.Errorf("plan with id=%d concurrently accessed: %w", id, core_errors.ErrNotFound)
		}
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23505" {
			return domain.Plan{}, fmt.Errorf("plan with this name already exists: %w", core_errors.ErrConflict)
		}
		return domain.Plan{}, fmt.Errorf("update plan: %w", err)
	}

	if replaceFeatures {
		if _, err := tx.Exec(ctx, `DELETE FROM chronos.plan_features WHERE plan_id = $1`, id); err != nil {
			return domain.Plan{}, fmt.Errorf("delete plan features: %w", err)
		}
		for position, text := range plan.Features {
			if _, err := tx.Exec(
				ctx,
				`INSERT INTO chronos.plan_features (plan_id, position, text) VALUES ($1, $2, $3)`,
				id, int16(position), text,
			); err != nil {
				return domain.Plan{}, fmt.Errorf("insert plan feature: %w", err)
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Plan{}, fmt.Errorf("commit patch plan transaction: %w", err)
	}

	return plan, nil
}
