package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *UsersRepository) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	INSERT INTO chronos.users (name, email, password_hash, created_at, updated_at)
	VALUES ($1, $2, $3, now(), now())
	RETURNING id, version, name, email, password_hash, role, plan, status, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, user.Name, user.Email, user.PasswordHash)

	var userModel UserModel
	err := row.Scan(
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
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) &&
			postgresError.Code == "23505" &&
			(postgresError.ConstraintName == "users_email_key" ||
				postgresError.ConstraintName == "users_email_lower_idx") {
			return domain.User{}, fmt.Errorf(
				"user with this email already exists: %w",
				core_errors.ErrConflict,
			)
		}

		return domain.User{}, fmt.Errorf("create user query: %w", err)
	}

	userDomain := domain.NewUser(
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
	)

	return userDomain, nil
}
