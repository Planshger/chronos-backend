package users_postgres_repository

import (
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

type UserModel struct {
	ID      int
	Version int64

	Name           string
	Email          string
	PasswordHash   string
	Role           domain.Role
	Plan           domain.NotPlan
	Status         domain.UserStatus
	TelegramLinked bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (m UserModel) toDomain() domain.User {
	return domain.User{
		ID:             m.ID,
		Version:        m.Version,
		Name:           m.Name,
		Email:          m.Email,
		PasswordHash:   m.PasswordHash,
		Role:           m.Role,
		Plan:           m.Plan,
		Status:         m.Status,
		TelegramLinked: m.TelegramLinked,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

const userSelect = `
	SELECT u.id, u.version, u.name, u.email, u.password_hash, u.role, u.plan, u.status,
	       EXISTS (SELECT 1 FROM chronos.telegram_links tl WHERE tl.web_user_id = u.id),
	       u.created_at, u.updated_at
	FROM chronos.users u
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
		&model.TelegramLinked,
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
