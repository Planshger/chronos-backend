package chat_transport_http

import (
	"context"
	"crypto/subtle"
	"net/http"
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_http_auth "github.com/Planshger/chronos-backend/internal/core/transport/http"
	core_http_server "github.com/Planshger/chronos-backend/internal/core/transport/http/server"
	"github.com/google/uuid"
)

type ChatHTTPHandler struct {
	chatService   ChatService
	internalToken string
	hub           *chatHub
}

type ChatService interface {
	GetMessages(ctx context.Context, userID, limit int) ([]domain.Message, error)
	CreateWebMessage(ctx context.Context, userID int, text string, clientMessageID uuid.UUID) (domain.Message, error)
	CreateLinkToken(ctx context.Context, userID int) (string, time.Time, error)
	LinkTelegram(ctx context.Context, token string, telegramID int64) (int, error)
	UnlinkTelegram(ctx context.Context, userID int) (bool, error)
	UnlinkTelegramID(ctx context.Context, telegramID int64) (int, error)
	CreateWebSocketTicket(ctx context.Context, userID int) (string, error)
	ConsumeWebSocketTicket(ctx context.Context, token string) (int, error)
	GetPendingWebMessages(ctx context.Context, limit int) ([]domain.Message, error)
	CreateTelegramMessage(ctx context.Context, telegramID, updateID int64, text string) (*domain.Message, error)
	CreateBotReply(ctx context.Context, userID int, telegramID *int64, replyToMessageID int64, text string) (domain.Message, error)
	MarkMessageProcessed(ctx context.Context, messageID int64) error
}

func NewChatHTTPHandler(chatService ChatService, internalToken string) *ChatHTTPHandler {
	return &ChatHTTPHandler{
		chatService:   chatService,
		internalToken: internalToken,
		hub:           newChatHub(),
	}
}

func (h *ChatHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodGet,
			Path:    "/messages",
			Handler: h.GetMessages,
		},
		{
			Method:  http.MethodPost,
			Path:    "/messages",
			Handler: h.CreateMessage,
		},
		{
			Method:  http.MethodPost,
			Path:    "/messages/ws-ticket",
			Handler: h.CreateWebSocketTicket,
		},
		{
			Method:  http.MethodGet,
			Path:    "/messages/ws",
			Handler: h.WebSocket,
		},
		{
			Method:  http.MethodPost,
			Path:    "/telegram/link-token",
			Handler: h.CreateLinkToken,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/telegram/link",
			Handler: h.UnlinkTelegram,
		},
		{
			Method:  http.MethodGet,
			Path:    "/internal/chat/messages",
			Handler: h.GetPendingWebMessages,
		},
		{
			Method:  http.MethodPost,
			Path:    "/internal/chat/messages",
			Handler: h.CreateInternalMessage,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/internal/chat/messages/{id}/processed",
			Handler: h.MarkMessageProcessed,
		},
		{
			Method:  http.MethodPost,
			Path:    "/internal/telegram/link",
			Handler: h.LinkTelegram,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/internal/telegram/link/{telegramId}",
			Handler: h.UnlinkTelegramID,
		},
	}
}

func (h *ChatHTTPHandler) AuthenticateInternal(next http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Internal-Token")
		if len(token) != len(h.internalToken) ||
			subtle.ConstantTimeCompare([]byte(token), []byte(h.internalToken)) != 1 {
			http.Error(rw, "internal authentication required", http.StatusUnauthorized)
			return
		}
		next(rw, r)
	}
}

func authenticatedUser(r *http.Request) (domain.User, bool) {
	return core_http_auth.AuthenticatedUserFromContext(r.Context())
}
