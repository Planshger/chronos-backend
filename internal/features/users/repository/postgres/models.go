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

func (m UserModel) toDomain() domain.User {
	return domain.User{
		ID:           m.ID,
		Version:      m.Version,
		Name:         m.Name,
		Email:        m.Email,
		PasswordHash: m.PasswordHash,
		Role:         m.Role,
		Plan:         m.Plan,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

const userSelect = `
	SELECT id, version, name, email, password_hash, role, plan, status, created_at, updated_at
	FROM chronos.users
`

func userScan(row interface{ Scan(...any) error }) (domain.User, error) {
	var model UserModel
	if err := row.Scan(
		&model.ID,
		&model.Version,
		&model.Name,
		&model.Email,
		&model.PasswordHash,
		&model.Role,
		&model.Plan,
		&model.Status,
		&model.CreatedAt,
		&model.UpdatedAt,
	); err != nil {
		return domain.User{}, err
	}

	return model.toDomain(), nil
}

func userDomainsFromModels(users []UserModel) []domain.User {
	userDomains := make([]domain.User, len(users))

	for i, user := range users {
		userDomains[i] = user.toDomain()
	}

	return userDomains
}
