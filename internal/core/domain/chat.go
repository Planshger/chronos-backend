package domain

import (
	"fmt"
	"strings"
	"time"

	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/google/uuid"
)

type MessageSource string

const (
	MessageSourceWeb      MessageSource = "web"
	MessageSourceTelegram MessageSource = "telegram"
	MessageSourceBot      MessageSource = "bot"
)

type Message struct {
	ID               int64
	UserID           int
	Text             string
	Source           MessageSource
	TelegramID       *int64
	TelegramUpdateID *int64
	ClientMessageID  *uuid.UUID
	ReplyToMessageID *int64
	CreatedAt        time.Time
	Processed        bool
}

func (m Message) Validate() error {
	if m.UserID < 1 {
		return fmt.Errorf("user id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	if text := strings.TrimSpace(m.Text); len([]rune(text)) == 0 || len([]rune(text)) > 4000 {
		return fmt.Errorf("message text must contain 1 to 4000 characters: %w", core_errors.ErrInvalidArgument)
	}

	if m.Source != MessageSourceWeb && m.Source != MessageSourceTelegram && m.Source != MessageSourceBot {
		return fmt.Errorf("invalid message source: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}
