package chat_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *ChatRepository) CreateWebSocketTicket(
	ctx context.Context,
	userID int,
	tokenHash []byte,
	expiresAt time.Time,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin chat WebSocket ticket transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `DELETE FROM chronos.chat_ws_tickets WHERE expires_at <= now()`); err != nil {
		return fmt.Errorf("remove expired chat WebSocket tickets: %w", err)
	}
	if _, err := tx.Exec(
		ctx,
		`INSERT INTO chronos.chat_ws_tickets (token_hash, user_id, expires_at)
		 VALUES ($1, $2, $3)`,
		tokenHash,
		userID,
		expiresAt,
	); err != nil {
		return fmt.Errorf("create chat WebSocket ticket: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit chat WebSocket ticket: %w", err)
	}
	return nil
}

func (r *ChatRepository) ConsumeWebSocketTicket(ctx context.Context, tokenHash []byte) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var userID int
	err := r.pool.QueryRow(
		ctx,
		`DELETE FROM chronos.chat_ws_tickets
		 WHERE token_hash = $1 AND expires_at > now()
		 RETURNING user_id`,
		tokenHash,
	).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("WebSocket ticket is invalid or expired: %w", core_errors.ErrUnauthorized)
	}
	if err != nil {
		return 0, fmt.Errorf("consume chat WebSocket ticket: %w", err)
	}
	return userID, nil
}
