package plans_postgres_repository

import (
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

type PlanModel struct {
	ID           int
	Version      int64
	Name         string
	Price        float64
	Description  string
	DurationDays int16
	Popular      bool
	Active       bool
	Trial        bool
	Features     []string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (m PlanModel) toDomain() domain.Plan {
	if m.Features == nil {
		m.Features = []string{}
	}
	return domain.Plan{
		ID:           m.ID,
		Version:      m.Version,
		Name:         m.Name,
		Price:        m.Price,
		Description:  m.Description,
		DurationDays: int(m.DurationDays),
		Popular:      m.Popular,
		Active:       m.Active,
		Trial:        m.Trial,
		Features:     m.Features,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

const planSelect = `
	SELECT p.id, p.version, p.name, p.price, p.description, p.duration_days,
	       p.popular, p.active, p.trial,
	       COALESCE((
	           SELECT array_agg(pf.text ORDER BY pf.position)
	           FROM chronos.plan_features pf
	           WHERE pf.plan_id = p.id
	       ), '{}'::TEXT[]) AS features,
	       p.created_at, p.updated_at
	FROM chronos.plans p
`

func scanPlan(row interface{ Scan(...any) error }) (domain.Plan, error) {
	var model PlanModel
	if err := row.Scan(
		&model.ID,
		&model.Version,
		&model.Name,
		&model.Price,
		&model.Description,
		&model.DurationDays,
		&model.Popular,
		&model.Active,
		&model.Trial,
		&model.Features,
		&model.CreatedAt,
		&model.UpdatedAt,
	); err != nil {
		return domain.Plan{}, err
	}

	return model.toDomain(), nil
}
