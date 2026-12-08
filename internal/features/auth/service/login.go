package auth_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

func (s *AuthService) Login(
	ctx context.Context,
	command LoginCommand,
) (domain.Auth, error) {
	if len([]byte(command.Password)) > 72 {
		return domain.Auth{}, core_errors.ErrUnauthorized
	}

	user, err := s.usersService.GetUserByEmail(ctx, command.Email)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return domain.Auth{}, core_errors.ErrUnauthorized
		}

		return domain.Auth{}, fmt.Errorf("get user for login: %w", err)
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(command.Password)) != nil {
		return domain.Auth{}, core_errors.ErrUnauthorized
	}

	if user.Status == domain.UserStatusBlocked || user.Status == domain.UserStatusNotActive {
		return domain.Auth{}, core_errors.ErrUnauthorized
	}

	auth, err := s.issueTokens(ctx, user)
	if err != nil {
		return domain.Auth{}, fmt.Errorf("issue tokens after login: %w", err)
	}

	return auth, nil
}
