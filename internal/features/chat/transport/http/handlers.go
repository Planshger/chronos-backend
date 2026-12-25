package chat_transport_http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_request "github.com/Planshger/chronos-backend/internal/core/transport/http/request"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

func (h *ChatHTTPHandler) GetMessages(rw http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r)
	if !ok {
		http.Error(rw, "authentication required", http.StatusUnauthorized)
		return
	}

	limit := 10
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 50 {
			writeError(rw, r, fmt.Errorf("limit must be between 1 and 50: %w", core_errors.ErrInvalidArgument), "invalid message limit")
			return
		}
		limit = parsed
	}

	messages, err := h.chatService.GetMessages(r.Context(), user.ID, limit)
	if err != nil {
		writeError(rw, r, err, "failed to get chat messages")
		return
	}
	core_http_response.NewHTTPResponseHandler(core_logger.FromContext(r.Context()), rw).
		JSONResponse(messagesDTOFromDomains(messages), http.StatusOK)
}

func (h *ChatHTTPHandler) CreateMessage(rw http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r)
	if !ok {
		http.Error(rw, "authentication required", http.StatusUnauthorized)
		return
	}

	var request CreateMessageRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		writeError(rw, r, err, "failed to decode chat message")
		return
	}
	clientMessageID, err := uuid.Parse(request.ClientMessageID)
	if err != nil {
		writeError(rw, r, fmt.Errorf("invalid clientMessageId: %w", core_errors.ErrInvalidArgument), "invalid chat message")
		return
	}
	message, err := h.chatService.CreateWebMessage(r.Context(), user.ID, request.Text, clientMessageID)
	if err != nil {
		writeError(rw, r, err, "failed to create chat message")
		return
	}
	response := messageDTOFromDomain(message)
	h.hub.broadcast(user.ID, socketEvent{Type: "message.created", Data: response})
	core_http_response.NewHTTPResponseHandler(core_logger.FromContext(r.Context()), rw).
		JSONResponse(response, http.StatusCreated)
}

func (h *ChatHTTPHandler) CreateLinkToken(rw http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r)
	if !ok {
		http.Error(rw, "authentication required", http.StatusUnauthorized)
		return
	}
	deepLink, expiresAt, err := h.chatService.CreateLinkToken(r.Context(), user.ID)
	if err != nil {
		writeError(rw, r, err, "failed to create Telegram link token")
		return
	}
	core_http_response.NewHTTPResponseHandler(core_logger.FromContext(r.Context()), rw).
		JSONResponse(LinkTokenResponse{DeepLink: deepLink, ExpiresAt: expiresAt}, http.StatusCreated)
}

func (h *ChatHTTPHandler) UnlinkTelegram(rw http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r)
	if !ok {
		http.Error(rw, "authentication required", http.StatusUnauthorized)
		return
	}
	unlinked, err := h.chatService.UnlinkTelegram(r.Context(), user.ID)
	if err != nil {
		writeError(rw, r, err, "failed to unlink Telegram account")
		return
	}
	if unlinked {
		h.hub.broadcast(user.ID, socketEvent{Type: "telegram.unlinked"})
	}
	rw.WriteHeader(http.StatusNoContent)
}

func (h *ChatHTTPHandler) CreateWebSocketTicket(rw http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r)
	if !ok {
		http.Error(rw, "authentication required", http.StatusUnauthorized)
		return
	}
	ticket, err := h.chatService.CreateWebSocketTicket(r.Context(), user.ID)
	if err != nil {
		writeError(rw, r, err, "failed to create chat WebSocket ticket")
		return
	}
	core_http_response.NewHTTPResponseHandler(core_logger.FromContext(r.Context()), rw).
		JSONResponse(WebSocketTicketResponse{Ticket: ticket}, http.StatusCreated)
}

func (h *ChatHTTPHandler) WebSocket(rw http.ResponseWriter, r *http.Request) {
	userID, err := h.chatService.ConsumeWebSocketTicket(r.Context(), r.URL.Query().Get("ticket"))
	if err != nil {
		http.Error(rw, "invalid or expired WebSocket ticket", http.StatusUnauthorized)
		return
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     func(*http.Request) bool { return true },
	}
	conn, err := upgrader.Upgrade(rw, r, nil)
	if err != nil {
		core_logger.FromContext(r.Context()).Warn("upgrade chat WebSocket", zap.Error(err))
		return
	}
	client := h.hub.register(userID, conn)
	defer h.hub.unregister(client)

	go h.writePump(client)
	conn.SetReadLimit(8 * 1024)
	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})
	for {
		var request socketRequest
		if err := conn.ReadJSON(&request); err != nil {
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				core_logger.FromContext(r.Context()).Debug("read chat WebSocket message", zap.Error(err))
			}
			return
		}
		h.handleSocketRequest(r.Context(), client, request)
	}
}

func (h *ChatHTTPHandler) handleSocketRequest(ctx context.Context, client *socketClient, request socketRequest) {
	if request.Type != "message.send" {
		h.sendClientEvent(client, socketEvent{Type: "error", Error: "unsupported event type"})
		return
	}
	if request.ClientMessageID == "" {
		h.sendClientEvent(client, socketEvent{Type: "error", Error: "clientMessageId is required"})
		return
	}
	clientMessageID, err := uuid.Parse(request.ClientMessageID)
	if err != nil {
		h.sendClientEvent(client, socketEvent{Type: "error", Error: "clientMessageId must be a UUID"})
		return
	}
	message, err := h.chatService.CreateWebMessage(ctx, client.userID, request.Text, clientMessageID)
	if err != nil {
		description := err.Error()
		if errors.Is(err, core_errors.ErrInvalidArgument) {
			description = "message text is invalid"
		}
		h.sendClientEvent(client, socketEvent{Type: "error", ClientMessageID: request.ClientMessageID, Error: description})
		return
	}
	response := messageDTOFromDomain(message)
	h.hub.broadcast(client.userID, socketEvent{Type: "message.created", Data: response})
	h.sendClientEvent(client, socketEvent{Type: "message.ack", ClientMessageID: request.ClientMessageID, Data: response})
}

func (h *ChatHTTPHandler) writePump(client *socketClient) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-client.done:
			return
		case message := <-client.send:
			_ = client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				client.stop()
				return
			}
		case <-ticker.C:
			_ = client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				client.stop()
				return
			}
		}
	}
}

func (h *ChatHTTPHandler) sendClientEvent(client *socketClient, event socketEvent) {
	message, err := json.Marshal(event)
	if err != nil {
		client.stop()
		return
	}
	select {
	case client.send <- message:
	default:
		client.stop()
	}
}

func (h *ChatHTTPHandler) GetPendingWebMessages(rw http.ResponseWriter, r *http.Request) {
	limit := 20
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 100 {
			writeError(rw, r, fmt.Errorf("limit must be between 1 and 100: %w", core_errors.ErrInvalidArgument), "invalid message limit")
			return
		}
		limit = parsed
	}
	messages, err := h.chatService.GetPendingWebMessages(r.Context(), limit)
	if err != nil {
		writeError(rw, r, err, "failed to get pending bot messages")
		return
	}
	core_http_response.NewHTTPResponseHandler(core_logger.FromContext(r.Context()), rw).
		JSONResponse(messagesDTOFromDomains(messages), http.StatusOK)
}

func (h *ChatHTTPHandler) CreateInternalMessage(rw http.ResponseWriter, r *http.Request) {
	var request InternalMessageRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		writeError(rw, r, err, "failed to decode internal chat message")
		return
	}

	var (
		message domain.Message
		err     error
	)
	switch request.Source {
	case domain.MessageSourceTelegram:
		if request.TelegramID == nil || request.TelegramUpdateID == nil {
			writeError(rw, r, fmt.Errorf("Telegram ID and update ID are required: %w", core_errors.ErrInvalidArgument), "invalid Telegram message")
			return
		}
		telegramID, parseErr := strconv.ParseInt(*request.TelegramID, 10, 64)
		if parseErr != nil || telegramID < 1 {
			writeError(rw, r, fmt.Errorf("Telegram ID must be positive: %w", core_errors.ErrInvalidArgument), "invalid Telegram message")
			return
		}
		created, createErr := h.chatService.CreateTelegramMessage(
			r.Context(),
			telegramID,
			*request.TelegramUpdateID,
			request.Text,
		)
		if createErr != nil {
			writeError(rw, r, createErr, "failed to save Telegram message")
			return
		}
		if created == nil {
			rw.WriteHeader(http.StatusNoContent)
			return
		}
		message = *created
	case domain.MessageSourceBot:
		var telegramID *int64
		if request.TelegramID != nil {
			value, parseErr := strconv.ParseInt(*request.TelegramID, 10, 64)
			if parseErr != nil || value < 1 {
				writeError(rw, r, fmt.Errorf("Telegram ID must be positive: %w", core_errors.ErrInvalidArgument), "invalid bot message")
				return
			}
			telegramID = &value
		}
		if request.ReplyToMessageID == nil {
			writeError(rw, r, fmt.Errorf("replyToMessageId is required: %w", core_errors.ErrInvalidArgument), "invalid bot message")
			return
		}
		message, err = h.chatService.CreateBotReply(r.Context(), request.UserID, telegramID, *request.ReplyToMessageID, request.Text)
	default:
		writeError(rw, r, fmt.Errorf("source must be telegram or bot: %w", core_errors.ErrInvalidArgument), "invalid internal chat message")
		return
	}
	if err != nil {
		writeError(rw, r, err, "failed to save internal chat message")
		return
	}

	response := messageDTOFromDomain(message)
	h.hub.broadcast(message.UserID, socketEvent{Type: "message.created", Data: response})
	core_http_response.NewHTTPResponseHandler(core_logger.FromContext(r.Context()), rw).
		JSONResponse(response, http.StatusCreated)
}

func (h *ChatHTTPHandler) MarkMessageProcessed(rw http.ResponseWriter, r *http.Request) {
	messageID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || messageID < 1 {
		writeError(rw, r, fmt.Errorf("message id must be positive: %w", core_errors.ErrInvalidArgument), "invalid message id")
		return
	}
	if err := h.chatService.MarkMessageProcessed(r.Context(), messageID); err != nil {
		writeError(rw, r, err, "failed to mark message processed")
		return
	}
	rw.WriteHeader(http.StatusNoContent)
}

func (h *ChatHTTPHandler) LinkTelegram(rw http.ResponseWriter, r *http.Request) {
	var request LinkTelegramRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		writeError(rw, r, err, "failed to decode Telegram link")
		return
	}
	telegramID, parseErr := strconv.ParseInt(request.TelegramID, 10, 64)
	if parseErr != nil || telegramID < 1 {
		writeError(rw, r, fmt.Errorf("Telegram ID must be positive: %w", core_errors.ErrInvalidArgument), "invalid Telegram ID")
		return
	}
	userID, err := h.chatService.LinkTelegram(r.Context(), request.Token, telegramID)
	if err != nil {
		writeError(rw, r, err, "failed to link Telegram account")
		return
	}
	h.hub.broadcast(userID, socketEvent{Type: "telegram.linked"})
	rw.WriteHeader(http.StatusNoContent)
}

func (h *ChatHTTPHandler) UnlinkTelegramID(rw http.ResponseWriter, r *http.Request) {
	telegramID, err := strconv.ParseInt(r.PathValue("telegramId"), 10, 64)
	if err != nil || telegramID < 1 {
		writeError(rw, r, fmt.Errorf("Telegram ID must be positive: %w", core_errors.ErrInvalidArgument), "invalid Telegram ID")
		return
	}
	userID, err := h.chatService.UnlinkTelegramID(r.Context(), telegramID)
	if err != nil {
		writeError(rw, r, err, "failed to unlink Telegram account")
		return
	}
	if userID > 0 {
		h.hub.broadcast(userID, socketEvent{Type: "telegram.unlinked"})
	}
	rw.WriteHeader(http.StatusNoContent)
}

func writeError(rw http.ResponseWriter, r *http.Request, err error, message string) {
	core_http_response.NewHTTPResponseHandler(core_logger.FromContext(r.Context()), rw).
		ErrorResponse(err, message)
}
