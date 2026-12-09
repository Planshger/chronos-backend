package domain

import (
	"fmt"
	"math"
	"time"

	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

type Plan struct {
	ID           int
	Version      int64
	Name         string
	Price        float64
	Description  string
	DurationDays int
	Popular      bool
	Active       bool
	Trial        bool
	Features     []string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewPlanUninitialized(
	name string,
	price float64,
	description string,
	durationDays int,
	popular bool,
	active bool,
	trial bool,
	features []string,
) Plan {
	return Plan{
		Name:         name,
		Price:        price,
		Description:  description,
		DurationDays: durationDays,
		Popular:      popular,
		Active:       active,
		Trial:        trial,
		Features:     features,
	}
}

func (p Plan) Validate() error {
	if length := len([]rune(p.Name)); length < 1 || length > 100 {
		return fmt.Errorf("plan name length must be between 1 and 100: %w", core_errors.ErrInvalidArgument)
	}
	if math.IsNaN(p.Price) || math.IsInf(p.Price, 0) || p.Price < 0 || p.Price > 99999999.99 {
		return fmt.Errorf("plan price must be between 0 and 99999999.99: %w", core_errors.ErrInvalidArgument)
	}
	if length := len([]rune(p.Description)); length < 1 || length > 500 {
		return fmt.Errorf("plan description length must be between 1 and 500: %w", core_errors.ErrInvalidArgument)
	}
	if p.DurationDays < 1 || p.DurationDays > 32767 {
		return fmt.Errorf("plan duration_days must be between 1 and 32767: %w", core_errors.ErrInvalidArgument)
	}
	if len(p.Features) > 1<<15 {
		return fmt.Errorf("plan cannot contain more than 32768 features: %w", core_errors.ErrInvalidArgument)
	}

	for _, feature := range p.Features {
		if length := len([]rune(feature)); length < 1 || length > 200 {
			return fmt.Errorf("plan feature text length must be between 1 and 200: %w", core_errors.ErrInvalidArgument)
		}
	}
	return nil
}

type PlanPatch struct {
	Name         Nulladle[string]
	Price        Nulladle[float64]
	Description  Nulladle[string]
	DurationDays Nulladle[int]
	Popular      Nulladle[bool]
	Active       Nulladle[bool]
	Trial        Nulladle[bool]
	Features     Nulladle[[]string]
}

func (p *PlanPatch) Apply(plan *Plan) error {
	tmp := *plan
	if p.Name.Set {
		if p.Name.Value == nil {
			return fmt.Errorf("name cannot be NULL: %w", core_errors.ErrInvalidArgument)
		}
		tmp.Name = *p.Name.Value
	}
	if p.Price.Set {
		if p.Price.Value == nil {
			return fmt.Errorf("price cannot be NULL: %w", core_errors.ErrInvalidArgument)
		}
		tmp.Price = *p.Price.Value
	}
	if p.Description.Set {
		if p.Description.Value == nil {
			return fmt.Errorf("description cannot be NULL: %w", core_errors.ErrInvalidArgument)
		}
		tmp.Description = *p.Description.Value
	}
	if p.DurationDays.Set {
		if p.DurationDays.Value == nil {
			return fmt.Errorf("duration_days cannot be NULL: %w", core_errors.ErrInvalidArgument)
		}
		tmp.DurationDays = *p.DurationDays.Value
	}
	if p.Popular.Set {
		if p.Popular.Value == nil {
			return fmt.Errorf("popular cannot be NULL: %w", core_errors.ErrInvalidArgument)
		}
		tmp.Popular = *p.Popular.Value
	}
	if p.Active.Set {
		if p.Active.Value == nil {
			return fmt.Errorf("active cannot be NULL: %w", core_errors.ErrInvalidArgument)
		}
		tmp.Active = *p.Active.Value
	}
	if p.Trial.Set {
		if p.Trial.Value == nil {
			return fmt.Errorf("trial cannot be NULL: %w", core_errors.ErrInvalidArgument)
		}
		tmp.Trial = *p.Trial.Value
	}
	if p.Features.Set {
		if p.Features.Value == nil {
			return fmt.Errorf("features cannot be NULL: %w", core_errors.ErrInvalidArgument)
		}
		tmp.Features = *p.Features.Value
	}
	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("validate patched plan: %w", err)
	}
	*plan = tmp
	return nil
}
