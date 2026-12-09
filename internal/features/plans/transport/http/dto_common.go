package plans_transport_http

import "github.com/Planshger/chronos-backend/internal/core/domain"

type PlanDTOResponse struct {
	ID           int      `json:"id"`
	Version      int64    `json:"version"`
	Name         string   `json:"name"`
	Price        float64  `json:"price"`
	Description  string   `json:"description"`
	DurationDays int      `json:"duration_days"`
	Popular      bool     `json:"popular"`
	Active       bool     `json:"active"`
	Trial        bool     `json:"trial"`
	Features     []string `json:"features"`
}

func planDTOFromDomain(plan domain.Plan) PlanDTOResponse {
	features := make([]string, len(plan.Features))
	copy(features, plan.Features)

	return PlanDTOResponse{
		ID:           plan.ID,
		Version:      plan.Version,
		Name:         plan.Name,
		Price:        plan.Price,
		Description:  plan.Description,
		DurationDays: plan.DurationDays,
		Popular:      plan.Popular,
		Active:       plan.Active,
		Trial:        plan.Trial,
		Features:     features,
	}
}

func plansDTOFromDomains(plans []domain.Plan) []PlanDTOResponse {
	result := make([]PlanDTOResponse, len(plans))
	for i, plan := range plans {
		result[i] = planDTOFromDomain(plan)
	}
	return result
}
