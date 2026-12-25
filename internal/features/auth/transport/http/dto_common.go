package auth_transport_http

import (
	"github.com/Planshger/chronos-backend/internal/core/domain"
	users_transport_http "github.com/Planshger/chronos-backend/internal/features/users/transport/http"
)

type RefreshDTOResponse struct {
	RefreshToken string
}

type AuthDTOResponse struct {
	User         users_transport_http.UserDTOResponse `json:"user"`
	AccessToken  string                               `json:"access_token"`
	RefreshToken string                               `json:"refresh_token"`
}

func authDTOFromDomain(auth domain.Auth) AuthDTOResponse {
	return AuthDTOResponse{
		User:         userDTOFromDomain(auth.User),
		AccessToken:  auth.AccessToken,
		RefreshToken: auth.RefreshToken,
	}
}

func userDTOFromDomain(user domain.User) users_transport_http.UserDTOResponse {
	return users_transport_http.UserDTOResponse{
		ID:       user.ID,
		Version:  user.Version,
		Name:     user.Name,
		Email:    user.Email,
		Role:     user.Role,
		Plan:     user.Plan,
		Status:   user.Status,
		TgLinked: user.TelegramLinked,
	}
}

func RegisterDTOFromDomain(auth domain.Auth) AuthDTOResponse {
	return authDTOFromDomain(auth)
}

func LoginDTOFromDomain(auth domain.Auth) AuthDTOResponse {
	return authDTOFromDomain(auth)
}
