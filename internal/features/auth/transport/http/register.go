package auth_transport_http

import (
	"net/http"

	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_request "github.com/Planshger/chronos-backend/internal/core/transport/http/request"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	auth_service "github.com/Planshger/chronos-backend/internal/features/auth/service"
)

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=3,max=100"`
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required"`
}

type RegisterResponse AuthDTOResponse

func (h *AuthHTTPHandler) Register(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request RegisterRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate registration request")

		return
	}

	result, err := h.authService.Register(ctx, registerDomainFromDTO(request))

	if err != nil {
		responseHandler.ErrorResponse(err, "failed to register user")
		return
	}

	response := RegisterResponse(RegisterDTOFromDomain(result))

	responseHandler.JSONResponse(response, http.StatusCreated)
}

func registerDomainFromDTO(dto RegisterRequest) auth_service.RegisterCommand {
	return auth_service.RegisterCommand{
		Name:     dto.Name,
		Email:    dto.Email,
		Password: dto.Password,
	}
}
