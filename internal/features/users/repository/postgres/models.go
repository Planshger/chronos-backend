package users_postgres_repository

import (
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

type UserModel struct {
	ID      int
	Version int64

	Name         string
	Email        string
	PasswordHash string
	Role         domain.Role
	Plan         domain.NotPlan
	Status       domain.UserStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func userDomainsFromModels(users []UserModel) []domain.User {
	userDomains := make([]domain.User, len(users))

	for i, user := range users {
		userDomains[i] = domain.NewUser(
			user.ID,
			user.Version,
			user.Name,
			user.Email,
			user.PasswordHash,
			user.Role,
			user.Plan,
			user.Status,
			user.CreatedAt,
			user.UpdatedAt,
		)
	}

	return userDomains
}
