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
	row := tx.QueryRow(ctx, query, plan.Name, plan.Price, plan.Description, plan.DurationDays, plan.Popular, plan.Active, plan.Trial)

	planModel := PlanModel{
		Name:         plan.Name,
		Price:        plan.Price,
		Description:  plan.Description,
		DurationDays: plan.DurationDays,
		Popular:      plan.Popular,
		Active:       plan.Active,
		Trial:        plan.Trial,
		Features:     plan.Features,
	}

	err = row.Scan(
		&planModel.ID,
		&planModel.Version,
		&planModel.CreatedAt,
		&planModel.UpdatedAt,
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
			planModel.ID, int16(position), text,
		); err != nil {
			return domain.Plan{}, fmt.Errorf("insert plan feature: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Plan{}, fmt.Errorf("commit create plan transaction: %w", err)
	}

	planDomain := planModel.toDomain()

	return planDomain, nil
}
