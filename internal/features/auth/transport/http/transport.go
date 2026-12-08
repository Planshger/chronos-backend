package auth_transport_http

import (
	"context"
	"net/http"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_http_server "github.com/Planshger/chronos-backend/internal/core/transport/http/server"
	auth_service "github.com/Planshger/chronos-backend/internal/features/auth/service"
)

type AuthHTTPHandler struct {
	authService AuthService
}

type AuthService interface {
	Register(
		ctx context.Context,
		command auth_service.RegisterCommand,
	) (domain.Auth, error)

	Login(
		ctx context.Context,
		command auth_service.LoginCommand,
	) (domain.Auth, error)

	AuthMe(ctx context.Context, accessToken string) (domain.User, error)

	Refresh(ctx context.Context, refreshToken string) (domain.Auth, error)

	Logout(ctx context.Context, refreshToken string) error
}

func NewAuthHTTPHandler(authService AuthService) *AuthHTTPHandler {
	return &AuthHTTPHandler{authService: authService}
}

func (h *AuthHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/register",
			Handler: h.Register,
		},
		{
			Method:  http.MethodPost,
			Path:    "/login",
			Handler: h.Login,
		},
		{
			Method:  http.MethodGet,
			Path:    "/auth_me",
			Handler: h.AuthMe,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/refresh",
			Handler: h.Refresh,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/logout",
			Handler: h.Logout,
		},
	}
}
