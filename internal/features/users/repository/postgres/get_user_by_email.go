package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *UsersRepository) GetUserByEmail(
	ctx context.Context,
	email string,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT id, version, name, email, password_hash, role, plan, status, created_at, updated_at
	FROM chronos.users
	WHERE lower(email) = $1
	`

	var userModel UserModel
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.Name,
		&userModel.Email,
		&userModel.PasswordHash,
		&userModel.Role,
		&userModel.Plan,
		&userModel.Status,
		&userModel.CreatedAt,
		&userModel.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user with email not found: %w", core_errors.ErrNotFound)
		}

		return domain.User{}, fmt.Errorf("query user by email: %w", err)
	}

	return domain.NewUser(
		userModel.ID,
		userModel.Version,
		userModel.Name,
		userModel.Email,
		userModel.PasswordHash,
		userModel.Role,
		userModel.Plan,
		userModel.Status,
		userModel.CreatedAt,
		userModel.UpdatedAt,
	), nil
}
