package auth_service

import (
	"context"
	"fmt"

	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return core_errors.ErrUnauthorized
	}

	if err := s.authRepository.RevokeRefreshToken(
		ctx,
		hashRefreshToken(refreshToken),
	); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	return nil
}
