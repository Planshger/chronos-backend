package auth_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *AuthRepository) CreateRefreshToken(
	ctx context.Context,
	userID int,
	tokenHash []byte,
	expiresAt time.Time,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
	INSERT INTO chronos.refresh_tokens (user_id, token_hash, expires_at)
	VALUES ($1, $2, $3)
	`
	if _, err := r.pool.Exec(ctx, query, userID, tokenHash, expiresAt); err != nil {
		return fmt.Errorf("insert refresh token: %w", err)
	}

	return nil
}

func (r *AuthRepository) RotateRefreshToken(
	ctx context.Context,
	tokenHash []byte,
	nextTokenHash []byte,
	expiresAt time.Time,
) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
	WITH consumed AS (
		UPDATE chronos.refresh_tokens
		SET revoked_at = now()
		WHERE token_hash = $1
		  AND revoked_at IS NULL
		  AND expires_at > now()
		RETURNING user_id
	)
	INSERT INTO chronos.refresh_tokens (user_id, token_hash, expires_at)
	SELECT user_id, $2, $3
	FROM consumed
	RETURNING user_id
	`

	var userID int
	err := r.pool.QueryRow(ctx, query, tokenHash, nextTokenHash, expiresAt).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("refresh token is invalid or expired: %w", core_errors.ErrUnauthorized)
		}

		return 0, fmt.Errorf("rotate refresh token: %w", err)
	}

	return userID, nil
}

func (r *AuthRepository) RevokeRefreshToken(
	ctx context.Context,
	tokenHash []byte,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
	UPDATE chronos.refresh_tokens
	SET revoked_at = now()
	WHERE token_hash = $1
	  AND revoked_at IS NULL
	`
	if _, err := r.pool.Exec(ctx, query, tokenHash); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	return nil
}
