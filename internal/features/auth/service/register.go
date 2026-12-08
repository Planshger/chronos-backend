package auth_service

import (
	"context"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	users_service "github.com/Planshger/chronos-backend/internal/features/users/service"
)

func (s *AuthService) Register(
	ctx context.Context,
	command RegisterCommand,
) (domain.Auth, error) {
	user, err := s.usersService.CreateUser(ctx, users_service.CreateUserCommand{
		Name:     command.Name,
		Email:    command.Email,
		Password: command.Password,
	})
	if err != nil {
		return domain.Auth{}, fmt.Errorf("register user: %w", err)
	}

	auth, err := s.issueTokens(ctx, user)
	if err != nil {
		return domain.Auth{}, fmt.Errorf("issue tokens after registration: %w", err)
	}

	return auth, nil
}
