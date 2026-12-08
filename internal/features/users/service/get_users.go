package users_service

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (s *UsersService) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
	filters domain.UserFilters,
	sort domain.UserSort,
) ([]domain.User, int, error) {
	if limit != nil && *limit < 0 {
		return nil, 0, fmt.Errorf(
			"limit must be non-negative: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if offset != nil && *offset < 0 {
		return nil, 0, fmt.Errorf(
			"offset must be non-negative: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if filters.Role != nil && *filters.Role != domain.RoleUser && *filters.Role != domain.RoleAdmin {
		return nil, 0, fmt.Errorf(
			"invalid role filter: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if filters.Status != nil &&
		*filters.Status != domain.UserStatusActive &&
		*filters.Status != domain.UserStatusBlocked &&
		*filters.Status != domain.UserStatusPendingPayment &&
		*filters.Status != domain.UserStatusNotActive {
		return nil, 0, fmt.Errorf(
			"invalid status filter: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if filters.Plan != nil && len([]rune(*filters.Plan)) > 30 {
		return nil, 0, fmt.Errorf(
			"invalid plan filter: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	switch sort.Field {
	case "", domain.UserSortFieldName, domain.UserSortFieldEmail,
		domain.UserSortFieldPlan, domain.UserSortFieldStatus, domain.UserSortFieldRole:
	default:
		return nil, 0, fmt.Errorf(
			"invalid user sort field: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	users, totalItems, err := s.usersRepository.GetUsers(
		ctx,
		limit,
		offset,
		filters,
		sort,
	)

	if err != nil {
		return nil, 0, fmt.Errorf("get users from repository: %w", err)
	}

	return users, totalItems, nil

}
