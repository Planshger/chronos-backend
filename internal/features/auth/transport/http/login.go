package auth_transport_http

import (
	"net/http"

	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_request "github.com/Planshger/chronos-backend/internal/core/transport/http/request"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	auth_service "github.com/Planshger/chronos-backend/internal/features/auth/service"
)

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse AuthDTOResponse

func (h *AuthHTTPHandler) Login(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request LoginRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate login request")

		return
	}

	result, err := h.authService.Login(ctx, loginDomainFromDTO(request))

	if err != nil {
		responseHandler.ErrorResponse(err, "failed to authenticate user")
		return
	}

	response := LoginResponse(LoginDTOFromDomain(result))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func loginDomainFromDTO(dto LoginRequest) auth_service.LoginCommand {
	return auth_service.LoginCommand{
		Email:    dto.Email,
		Password: dto.Password,
	}
}
