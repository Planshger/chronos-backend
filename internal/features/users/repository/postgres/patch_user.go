package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *UsersRepository) PatchUser(
	ctx context.Context,
	id int,
	user domain.User,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	UPDATE chronos.users
	SET name = $1, email = $2, plan = $3, status = $4, version = version + 1
	WHERE id = $5 AND version = $6
	RETURNING id, version, name, email, role, plan, status
	`
	row := r.pool.QueryRow(
		ctx,
		query,
		user.Name,
		user.Email,
		user.Plan,
		user.Status,
		id,
		user.Version,
	)

	var userModel UserModel
	err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.Name,
		&userModel.Email,
		&userModel.Role,
		&userModel.Plan,
		&userModel.Status,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, fmt.Errorf(
				"user with id='%d' concurrently accessed: %w",
				id,
				core_errors.ErrNotFound,
			)
		}

		return domain.User{}, fmt.Errorf("scan user: %w", err)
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
