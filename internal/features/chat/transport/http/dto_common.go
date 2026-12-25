package chat_transport_http

import (
	"strconv"
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

type MessageDTOResponse struct {
	ID               int64                `json:"id"`
	Text             string               `json:"text"`
	Source           domain.MessageSource `json:"source"`
	UserID           string               `json:"userId"`
	TelegramID       *string              `json:"telegramId"`
	ReplyToMessageID *int64               `json:"replyToMessageId,omitempty"`
	CreatedAt        time.Time            `json:"createdAt"`
	Processed        bool                 `json:"processed"`
}

type CreateMessageRequest struct {
	Text            string `json:"text"`
	ClientMessageID string `json:"clientMessageId"`
}

type InternalMessageRequest struct {
	Text             string               `json:"text"`
	Source           domain.MessageSource `json:"source"`
	UserID           int                  `json:"userId"`
	TelegramID       *string              `json:"telegramId"`
	TelegramUpdateID *int64               `json:"telegramUpdateId"`
	ReplyToMessageID *int64               `json:"replyToMessageId"`
}

type LinkTokenResponse struct {
	DeepLink  string    `json:"deepLink"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type WebSocketTicketResponse struct {
	Ticket string `json:"ticket"`
}

type LinkTelegramRequest struct {
	Token      string `json:"token"`
	TelegramID string `json:"telegramId"`
}

type socketRequest struct {
	Type            string `json:"type"`
	Text            string `json:"text"`
	ClientMessageID string `json:"clientMessageId"`
}

type socketEvent struct {
	Type            string `json:"type"`
	ClientMessageID string `json:"clientMessageId,omitempty"`
	Data            any    `json:"data,omitempty"`
	Error           string `json:"error,omitempty"`
}

func messageDTOFromDomain(message domain.Message) MessageDTOResponse {
	var telegramID *string
	if message.TelegramID != nil {
		value := strconv.FormatInt(*message.TelegramID, 10)
		telegramID = &value
	}
	return MessageDTOResponse{
		ID:               message.ID,
		Text:             message.Text,
		Source:           message.Source,
		UserID:           strconv.Itoa(message.UserID),
		TelegramID:       telegramID,
		ReplyToMessageID: message.ReplyToMessageID,
		CreatedAt:        message.CreatedAt,
		Processed:        message.Processed,
	}
}

func messagesDTOFromDomains(messages []domain.Message) []MessageDTOResponse {
	result := make([]MessageDTOResponse, len(messages))
	for i, message := range messages {
		result[i] = messageDTOFromDomain(message)
	}
	return result
}
