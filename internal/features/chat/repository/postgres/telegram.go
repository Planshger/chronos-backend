package chat_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *ChatRepository) CreateLinkToken(
	ctx context.Context,
	userID int,
	tokenHash []byte,
	expiresAt time.Time,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin Telegram link token transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx,
		`DELETE FROM chronos.telegram_link_tokens
		 WHERE user_id = $1 OR expires_at <= now() OR consumed_at IS NOT NULL`,
		userID,
	); err != nil {
		return fmt.Errorf("remove stale Telegram link tokens: %w", err)
	}
	if _, err := tx.Exec(
		ctx,
		`INSERT INTO chronos.telegram_link_tokens (token_hash, user_id, expires_at)
		 VALUES ($1, $2, $3)`,
		tokenHash,
		userID,
		expiresAt,
	); err != nil {
		return fmt.Errorf("create Telegram link token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit Telegram link: %w", err)
	}
	return nil
}

func (r *ChatRepository) ConsumeLinkToken(
	ctx context.Context,
	tokenHash []byte,
	telegramID int64,
) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin Telegram link transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID int
	err = tx.QueryRow(
		ctx,
		`UPDATE chronos.telegram_link_tokens
		 SET consumed_at = now()
		 WHERE token_hash = $1 AND consumed_at IS NULL AND expires_at > now()
		 RETURNING user_id`,
		tokenHash,
	).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("Telegram link token is invalid or expired: %w", core_errors.ErrNotFound)
	}
	if err != nil {
		return 0, fmt.Errorf("consume Telegram link token: %w", err)
	}

	if _, err := tx.Exec(
		ctx,
		`INSERT INTO chronos.telegram_links (telegram_id, web_user_id)
		 VALUES ($1, $2)
		 ON CONFLICT (web_user_id)
		 DO UPDATE SET telegram_id = EXCLUDED.telegram_id, linked_at = now()`,
		telegramID,
		userID,
	); err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23505" {
			return 0, fmt.Errorf("Telegram account is already linked to another user: %w", core_errors.ErrConflict)
		}
		return 0, fmt.Errorf("save Telegram link: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit Telegram link: %w", err)
	}
	return userID, nil
}

func (r *ChatRepository) GetUserIDByTelegramID(ctx context.Context, telegramID int64) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var userID int
	err := r.pool.QueryRow(
		ctx,
		`SELECT web_user_id FROM chronos.telegram_links WHERE telegram_id = $1`,
		telegramID,
	).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("Telegram account is not linked: %w", core_errors.ErrNotFound)
		}
		return 0, fmt.Errorf("get web user by Telegram ID: %w", err)
	}
	return userID, nil
}

func (r *ChatRepository) UnlinkTelegramUser(ctx context.Context, userID int) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tag, err := r.pool.Exec(ctx, `DELETE FROM chronos.telegram_links WHERE web_user_id = $1`, userID)
	if err != nil {
		return false, fmt.Errorf("unlink Telegram user: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *ChatRepository) UnlinkByTelegramID(ctx context.Context, telegramID int64) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var userID int
	err := r.pool.QueryRow(
		ctx,
		`DELETE FROM chronos.telegram_links WHERE telegram_id = $1 RETURNING web_user_id`,
		telegramID,
	).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("unlink Telegram account: %w", err)
	}
	return userID, nil
}
