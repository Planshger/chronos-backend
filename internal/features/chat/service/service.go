package chat_service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/google/uuid"
)

type ChatService struct {
	repository ChatRepository
	config     Config
}

type ChatRepository interface {
	CreateMessage(ctx context.Context, message domain.Message) (domain.Message, error)
	GetMessagesByUserID(ctx context.Context, userID, limit int) ([]domain.Message, error)
	GetPendingWebMessages(ctx context.Context, limit int) ([]domain.Message, error)
	MarkMessageProcessed(ctx context.Context, messageID int64) error
	CreateLinkToken(ctx context.Context, userID int, tokenHash []byte, expiresAt time.Time) error
	ConsumeLinkToken(ctx context.Context, tokenHash []byte, telegramID int64) (int, error)
	GetUserIDByTelegramID(ctx context.Context, telegramID int64) (int, error)
	UnlinkTelegramUser(ctx context.Context, userID int) (bool, error)
	UnlinkByTelegramID(ctx context.Context, telegramID int64) (int, error)
	CreateWebSocketTicket(ctx context.Context, userID int, tokenHash []byte, expiresAt time.Time) error
	ConsumeWebSocketTicket(ctx context.Context, tokenHash []byte) (int, error)
}

func NewChatService(repository ChatRepository, config Config) *ChatService {
	return &ChatService{repository: repository, config: config}
}

func (s *ChatService) GetMessages(ctx context.Context, userID, limit int) ([]domain.Message, error) {
	if limit < 1 || limit > 50 {
		limit = 10
	}
	return s.repository.GetMessagesByUserID(ctx, userID, limit)
}

func (s *ChatService) CreateWebMessage(
	ctx context.Context,
	userID int,
	text string,
	clientMessageID uuid.UUID,
) (domain.Message, error) {
	message := domain.Message{
		UserID:          userID,
		Text:            strings.TrimSpace(text),
		Source:          domain.MessageSourceWeb,
		ClientMessageID: &clientMessageID,
	}
	if err := message.Validate(); err != nil {
		return domain.Message{}, err
	}
	return s.repository.CreateMessage(ctx, message)
}

func (s *ChatService) CreateLinkToken(ctx context.Context, userID int) (string, time.Time, error) {
	token, tokenHash, err := newToken()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("generate Telegram link token: %w", err)
	}
	expiresAt := time.Now().UTC().Add(10 * time.Minute)
	if err := s.repository.CreateLinkToken(ctx, userID, tokenHash, expiresAt); err != nil {
		return "", time.Time{}, err
	}
	deepLink := fmt.Sprintf("https://t.me/%s?start=%s", s.config.BotUsername, token)
	return deepLink, expiresAt, nil
}

func (s *ChatService) LinkTelegram(ctx context.Context, token string, telegramID int64) (int, error) {
	if telegramID < 1 || token == "" {
		return 0, fmt.Errorf("token and positive Telegram ID are required: %w", core_errors.ErrInvalidArgument)
	}
	return s.repository.ConsumeLinkToken(ctx, hashToken(token), telegramID)
}

func (s *ChatService) UnlinkTelegram(ctx context.Context, userID int) (bool, error) {
	return s.repository.UnlinkTelegramUser(ctx, userID)
}

func (s *ChatService) UnlinkTelegramID(ctx context.Context, telegramID int64) (int, error) {
	return s.repository.UnlinkByTelegramID(ctx, telegramID)
}

func (s *ChatService) CreateWebSocketTicket(ctx context.Context, userID int) (string, error) {
	token, tokenHash, err := newToken()
	if err != nil {
		return "", fmt.Errorf("generate WebSocket ticket: %w", err)
	}
	expiresAt := time.Now().UTC().Add(time.Minute)
	if err := s.repository.CreateWebSocketTicket(ctx, userID, tokenHash, expiresAt); err != nil {
		return "", err
	}
	return token, nil
}

func (s *ChatService) ConsumeWebSocketTicket(ctx context.Context, token string) (int, error) {
	if token == "" {
		return 0, fmt.Errorf("WebSocket ticket is required: %w", core_errors.ErrUnauthorized)
	}
	return s.repository.ConsumeWebSocketTicket(ctx, hashToken(token))
}

func (s *ChatService) GetPendingWebMessages(ctx context.Context, limit int) ([]domain.Message, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repository.GetPendingWebMessages(ctx, limit)
}

func (s *ChatService) CreateTelegramMessage(
	ctx context.Context,
	telegramID int64,
	updateID int64,
	text string,
) (*domain.Message, error) {
	userID, err := s.repository.GetUserIDByTelegramID(ctx, telegramID)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	message := domain.Message{
		UserID:           userID,
		Text:             strings.TrimSpace(text),
		Source:           domain.MessageSourceTelegram,
		TelegramID:       &telegramID,
		TelegramUpdateID: &updateID,
		Processed:        true,
	}
	if err := message.Validate(); err != nil {
		return nil, err
	}
	created, err := s.repository.CreateMessage(ctx, message)
	if err != nil {
		return nil, err
	}
	if created.TelegramID == nil || *created.TelegramID != telegramID {
		return nil, fmt.Errorf("Telegram update ID is already associated with another account: %w", core_errors.ErrConflict)
	}
	return &created, nil
}

func (s *ChatService) CreateBotReply(
	ctx context.Context,
	userID int,
	telegramID *int64,
	replyToMessageID int64,
	text string,
) (domain.Message, error) {
	message := domain.Message{
		UserID:           userID,
		Text:             strings.TrimSpace(text),
		Source:           domain.MessageSourceBot,
		TelegramID:       telegramID,
		ReplyToMessageID: &replyToMessageID,
		Processed:        true,
	}
	if replyToMessageID < 1 {
		return domain.Message{}, fmt.Errorf("replyToMessageId must be positive: %w", core_errors.ErrInvalidArgument)
	}
	if err := message.Validate(); err != nil {
		return domain.Message{}, err
	}
	return s.repository.CreateMessage(ctx, message)
}

func (s *ChatService) MarkMessageProcessed(ctx context.Context, messageID int64) error {
	return s.repository.MarkMessageProcessed(ctx, messageID)
}

func newToken() (string, []byte, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(value)
	return token, hashToken(token), nil
}

func hashToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
