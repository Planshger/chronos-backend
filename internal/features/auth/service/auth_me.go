package auth_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (s *AuthService) AuthMe(
	ctx context.Context,
	accessToken string,
) (domain.User, error) {
	userID, err := s.userIDFromAccessToken(accessToken)
	if err != nil {
		return domain.User{}, err
	}

	user, err := s.usersService.GetUser(ctx, userID)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return domain.User{}, core_errors.ErrUnauthorized
		}

		return domain.User{}, fmt.Errorf("get authenticated user: %w", err)
	}

	if user.Status == domain.UserStatusBlocked || user.Status == domain.UserStatusNotActive {
		return domain.User{}, core_errors.ErrUnauthorized
	}

	return user, nil
}
