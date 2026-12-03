package users_transport_http

import (
	"net/http"

	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_request "github.com/Planshger/chronos-backend/internal/core/transport/http/request"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	users_services "github.com/Planshger/chronos-backend/internal/features/users/service"
)

type CreateUserRequest struct {
	Name     string `json:"name" validate:"required,min=3,max=100"`
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required"`
}

type CreateUserResponse UserDTOResponse

func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request CreateUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")

		return
	}

	userDomain, err := h.usersService.CreateUser(ctx, domainFromDTO(request))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create user")

		return
	}

	response := CreateUserResponse(userDTOFromDomain(userDomain))

	responseHandler.JSONResponse(response, http.StatusCreated)
}

func domainFromDTO(dto CreateUserRequest) users_services.CreateUserCommand {
	return users_services.CreateUserCommand{
		Name:     dto.Name,
		Email:    dto.Email,
		Password: dto.Password,
	}
}
