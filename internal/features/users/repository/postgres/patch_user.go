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
	UPDATE chronos.users AS u
	SET name = $1, email = $2, plan = $3, status = $4, version = version + 1
	WHERE u.id = $5 AND u.version = $6
	RETURNING u.id, u.version, u.name, u.email, u.role, u.plan, u.status,
	          EXISTS (SELECT 1 FROM chronos.telegram_links tl WHERE tl.web_user_id = u.id)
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
		&userModel.TelegramLinked,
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

	return userModel.toDomain(), nil
}
