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

	users, totalItems, err := s.usersRepository.GetUsers(
		ctx,
		limit,
		offset,
	)

	if err != nil {
		return nil, 0, fmt.Errorf("get users from repository: %w", err)
	}

	return users, totalItems, nil

}
