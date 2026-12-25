package chat_service

import (
	"fmt"
	"strings"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	InternalToken string `envconfig:"INTERNAL_TOKEN" required:"true"`
	BotUsername   string `envconfig:"BOT_USERNAME" default:"AssistFromChronos_bot"`
}

func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("CHAT", &config); err != nil {
		return Config{}, fmt.Errorf("process chat config: %w", err)
	}
	if len(config.InternalToken) < 32 {
		return Config{}, fmt.Errorf("CHAT_INTERNAL_TOKEN must contain at least 32 characters")
	}
	config.BotUsername = strings.TrimPrefix(config.BotUsername, "@")
	if config.BotUsername == "" {
		return Config{}, fmt.Errorf("CHAT_BOT_USERNAME must not be empty")
	}
	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("get chat config: %w", err))
	}
	return config
}
