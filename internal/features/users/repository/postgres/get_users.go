package users_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (r *UsersRepository) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
	filters domain.UserFilters,
	sort domain.UserSort,
) ([]domain.User, int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sortColumns := map[domain.UserSortField]string{
		domain.UserSortFieldName:   "name",
		domain.UserSortFieldEmail:  "email",
		domain.UserSortFieldPlan:   "plan",
		domain.UserSortFieldStatus: "status",
		domain.UserSortFieldRole:   "role",
	}
	sortColumn := "id"
	if sort.Field != "" {
		var ok bool
		sortColumn, ok = sortColumns[sort.Field]
		if !ok {
			return nil, 0, fmt.Errorf(
				"unsupported sort field %q: %w",
				sort.Field,
				core_errors.ErrInvalidArgument,
			)
		}
	}

	orderBy := "id ASC"
	if sort.Descending {
		orderBy = sortColumn + " DESC, id ASC"
	} else if sort.Field != "" {
		orderBy = sortColumn + " ASC, id ASC"
	}

	where := `
	WHERE ($1::varchar IS NULL OR role = $1)
	  AND ($2::varchar IS NULL OR plan = $2)
	  AND ($3::varchar IS NULL OR status = $3)
	  AND ($4::varchar IS NULL OR name = $4)
	  AND ($5::varchar IS NULL OR email = $5)
	`
	filterArgs := []any{
		filters.Role,
		filters.Plan,
		filters.Status,
		filters.Name,
		filters.Email,
	}

	var totalItems int
	err := r.pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM chronos.users`+where,
		filterArgs...,
	).Scan(&totalItems)
	if err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	query := `
	SELECT u.id, u.version, u.name, u.email, u.role, u.plan, u.status,
	       EXISTS (SELECT 1 FROM chronos.telegram_links tl WHERE tl.web_user_id = u.id)
	FROM chronos.users u
	` + where + `
	ORDER BY ` + orderBy + `
	LIMIT $6
	OFFSET $7
	`
	args := append(filterArgs, limit, offset)
	rows, err := r.pool.Query(
		ctx,
		query,
		args...,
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
			&userModel.TelegramLinked,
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
