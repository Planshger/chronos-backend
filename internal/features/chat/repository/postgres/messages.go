package chat_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const messageColumns = `
	id, user_id, text, source, telegram_id, telegram_update_id,
	client_message_id, reply_to_message_id, created_at, processed
`

func (r *ChatRepository) CreateMessage(
	ctx context.Context,
	message domain.Message,
) (domain.Message, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `INSERT INTO chronos.messages (user_id, text, source, telegram_id, telegram_update_id, client_message_id, reply_to_message_id, processed)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	if message.ClientMessageID != nil {
		query += ` ON CONFLICT (user_id, client_message_id) DO UPDATE SET client_message_id = EXCLUDED.client_message_id`
	} else if message.ReplyToMessageID != nil {
		query += ` ON CONFLICT (reply_to_message_id) DO UPDATE SET reply_to_message_id = EXCLUDED.reply_to_message_id`
	} else if message.TelegramUpdateID != nil {
		query += ` ON CONFLICT (telegram_update_id) DO NOTHING`
	}
	query += ` RETURNING ` + messageColumns

	created, err := scanMessage(r.pool.QueryRow(
		ctx,
		query,
		message.UserID,
		message.Text,
		message.Source,
		message.TelegramID,
		message.TelegramUpdateID,
		message.ClientMessageID,
		message.ReplyToMessageID,
		message.Processed,
	))
	if err == nil {
		return created, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) || message.TelegramUpdateID == nil {
		return domain.Message{}, fmt.Errorf("insert chat message: %w", err)
	}

	created, err = scanMessage(r.pool.QueryRow(
		ctx,
		`SELECT `+messageColumns+` FROM chronos.messages WHERE telegram_update_id = $1`,
		*message.TelegramUpdateID,
	))
	if err != nil {
		return domain.Message{}, fmt.Errorf("get duplicate Telegram update: %w", err)
	}
	return created, nil
}

func (r *ChatRepository) GetMessagesByUserID(
	ctx context.Context,
	userID int,
	limit int,
) ([]domain.Message, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	rows, err := r.pool.Query(
		ctx,
		`SELECT `+messageColumns+`
		 FROM chronos.messages
		 WHERE user_id = $1
		 ORDER BY id DESC
		 LIMIT $2`,
		userID,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query chat messages: %w", err)
	}
	defer rows.Close()

	messages := make([]domain.Message, 0)
	for rows.Next() {
		message, err := scanMessage(rows)
		if err != nil {
			return nil, fmt.Errorf("scan chat message: %w", err)
		}
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chat messages: %w", err)
	}
	return messages, nil
}

func (r *ChatRepository) GetPendingWebMessages(
	ctx context.Context,
	limit int,
) ([]domain.Message, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	rows, err := r.pool.Query(
		ctx,
		`SELECT m.id, m.user_id, m.text, m.source, tl.telegram_id, m.telegram_update_id,
		        m.client_message_id, m.reply_to_message_id, m.created_at, m.processed
		 FROM chronos.messages m
		 LEFT JOIN chronos.telegram_links tl ON tl.web_user_id = m.user_id
		 WHERE m.source = 'web' AND m.processed = false
		 ORDER BY m.id
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query pending web messages: %w", err)
	}
	defer rows.Close()

	messages := make([]domain.Message, 0)
	for rows.Next() {
		message, err := scanMessage(rows)
		if err != nil {
			return nil, fmt.Errorf("scan pending web message: %w", err)
		}
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pending web messages: %w", err)
	}
	return messages, nil
}

func (r *ChatRepository) MarkMessageProcessed(ctx context.Context, messageID int64) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tag, err := r.pool.Exec(
		ctx,
		`UPDATE chronos.messages SET processed = true WHERE id = $1 AND source = 'web'`,
		messageID,
	)
	if err != nil {
		return fmt.Errorf("mark web message processed: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("web message with id %d was not found", messageID)
	}
	return nil
}

func scanMessage(row interface{ Scan(...any) error }) (domain.Message, error) {
	var message domain.Message
	var source string
	var telegramID, telegramUpdateID, replyToMessageID pgtype.Int8
	var clientMessageID pgtype.UUID
	if err := row.Scan(
		&message.ID,
		&message.UserID,
		&message.Text,
		&source,
		&telegramID,
		&telegramUpdateID,
		&clientMessageID,
		&replyToMessageID,
		&message.CreatedAt,
		&message.Processed,
	); err != nil {
		return domain.Message{}, err
	}
	message.Source = domain.MessageSource(source)
	if telegramID.Valid {
		value := telegramID.Int64
		message.TelegramID = &value
	}
	if telegramUpdateID.Valid {
		value := telegramUpdateID.Int64
		message.TelegramUpdateID = &value
	}
	if clientMessageID.Valid {
		value, err := uuid.FromBytes(clientMessageID.Bytes[:])
		if err != nil {
			return domain.Message{}, fmt.Errorf("decode client message id: %w", err)
		}
		message.ClientMessageID = &value
	}
	if replyToMessageID.Valid {
		value := replyToMessageID.Int64
		message.ReplyToMessageID = &value
	}
	return message, nil
}
