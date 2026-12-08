package users_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

func (r *UsersRepository) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]domain.User, int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var totalItems int
	err := r.pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM chronos.users`,
	).Scan(&totalItems)
	if err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	query := `
	SELECT id, version, name, email, role, plan, status
	FROM chronos.users
	ORDER BY id ASC
	LIMIT $1
	OFFSET $2
	`
	rows, err := r.pool.Query(
		ctx,
		query,
		limit,
		offset,
	)

	if err != nil {
		return nil, 0, fmt.Errorf("select users: %w", err)
	}
	defer rows.Close()

	var userModels []UserModel
	for rows.Next() {
		var userModel UserModel

		err := rows.Scan(
			&userModel.ID,
			&userModel.Version,
			&userModel.Name,
			&userModel.Email,
			&userModel.Role,
			&userModel.Plan,
			&userModel.Status,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("scan users: %w", err)
		}

		userModels = append(userModels, userModel)

	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("next rows: %w", err)
	}

	userDomains := userDomainsFromModels(userModels)

	return userDomains, totalItems, nil

}
