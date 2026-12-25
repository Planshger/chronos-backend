package users_transport_http

import "github.com/Planshger/chronos-backend/internal/core/domain"

type UserDTOResponse struct {
	ID       int               `json:"id"`
	Version  int64             `json:"version"`
	Name     string            `json:"name"`
	Email    string            `json:"email"`
	Role     domain.Role       `json:"role"`
	Plan     domain.NotPlan    `json:"plan"`
	Status   domain.UserStatus `json:"status"`
	TgLinked bool              `json:"tgLinked"`
}

func userDTOFromDomain(user domain.User) UserDTOResponse {
	return UserDTOResponse{
		ID:       user.ID,
		Version:  user.Version,
		Name:     user.Name,
		Email:    user.Email,
		Role:     user.Role,
		Plan:     user.Plan,
		Status:   user.Status,
		TgLinked: user.TelegramLinked,
	}
}

func usersDTOFromDomains(users []domain.User) []UserDTOResponse {
	usersDTO := make([]UserDTOResponse, len(users))

	for i, user := range users {
		usersDTO[i] = userDTOFromDomain(user)
	}

	return usersDTO
}
