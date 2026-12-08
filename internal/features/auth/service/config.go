package auth_service

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	JWTSecret       string        `envconfig:"JWT_SECRET" required:"true"`
	AccessTokenTTL  time.Duration `envconfig:"ACCESS_TOKEN_TTL" default:"15m"`
	RefreshTokenTTL time.Duration `envconfig:"REFRESH_TOKEN_TTL" default:"720h"`
}

func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("AUTH", &config); err != nil {
		return Config{}, fmt.Errorf("process auth config: %w", err)
	}

	if len([]byte(config.JWTSecret)) < 32 {
		return Config{}, fmt.Errorf("AUTH_JWT_SECRET must contain at least 32 bytes")
	}

	if config.AccessTokenTTL <= 0 {
		return Config{}, fmt.Errorf("AUTH_ACCESS_TOKEN_TTL must be positive")
	}

	if config.RefreshTokenTTL <= 0 {
		return Config{}, fmt.Errorf("AUTH_REFRESH_TOKEN_TTL must be positive")
	}

	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("get auth config: %w", err))
	}

	return config
}
