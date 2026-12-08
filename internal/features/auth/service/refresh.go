package auth_service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (s *AuthService) Refresh(
	ctx context.Context,
	refreshToken string,
) (domain.Auth, error) {
	nextRefreshToken, err := newRefreshToken()
	if err != nil {
		return domain.Auth{}, fmt.Errorf("generate refresh token: %w", err)
	}

	nextRefreshExpiresAt := time.Now().UTC().Add(s.config.RefreshTokenTTL)
	nextHash := hashRefreshToken(nextRefreshToken)
	userID, err := s.authRepository.RotateRefreshToken(
		ctx,
		hashRefreshToken(refreshToken),
		nextHash,
		nextRefreshExpiresAt,
	)
	if err != nil {
		return domain.Auth{}, fmt.Errorf("rotate refresh token: %w", err)
	}

	user, err := s.usersService.GetUser(ctx, userID)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return domain.Auth{}, core_errors.ErrUnauthorized
		}

		return domain.Auth{}, fmt.Errorf("get user for refreshed session: %w", err)
	}

	if user.Status == domain.UserStatusBlocked || user.Status == domain.UserStatusNotActive {
		if err := s.authRepository.RevokeRefreshToken(ctx, nextHash); err != nil {
			return domain.Auth{}, fmt.Errorf("revoke blocked user's refresh token: %w", err)
		}

		return domain.Auth{}, core_errors.ErrUnauthorized
	}

	accessToken, _, err := s.newAccessToken(user.ID)
	if err != nil {
		return domain.Auth{}, fmt.Errorf("generate access token: %w", err)
	}

	return domain.Auth{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: nextRefreshToken,
	}, nil
}
