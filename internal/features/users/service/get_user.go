package users_service

import (
	"context"
	"fmt"
	"strings"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

func (s *UsersService) GetUser(
	ctx context.Context,
	id int,
) (domain.User, error) {
	user, err := s.usersRepository.GetUser(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user from repository: %w", err)
	}

	return user, nil
}

func (s *UsersService) GetUserByEmail(
	ctx context.Context,
	email string,
) (domain.User, error) {
	user, err := s.usersRepository.GetUserByEmail(
		ctx,
		strings.ToLower(strings.TrimSpace(email)),
	)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by email from repository: %w", err)
	}

	return user, nil
}
