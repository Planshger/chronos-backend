package statistics_transport_http

import "github.com/Planshger/chronos-backend/internal/core/domain"

type UserStatisticsDTOResponse struct {
	ID             int    `json:"id"`
	UserID         int    `json:"userId"`
	Type           string `json:"type"`
	TotalTasks     int    `json:"totalTasks"`
	CompletedTasks int    `json:"completedTasks"`
}

func statisticsDTOFromDomains(statistics []domain.UserStatistics) []UserStatisticsDTOResponse {
	result := make([]UserStatisticsDTOResponse, len(statistics))
	for i, statistic := range statistics {
		result[i] = UserStatisticsDTOResponse{
			ID:             statistic.ID,
			UserID:         statistic.UserID,
			Type:           statistic.Type,
			TotalTasks:     statistic.TotalTasks,
			CompletedTasks: statistic.CompletedTasks,
		}
	}

	return result
}
