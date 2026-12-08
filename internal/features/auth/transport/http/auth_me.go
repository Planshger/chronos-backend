package auth_transport_http

import (
	"net/http"

	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	users_transport_http "github.com/Planshger/chronos-backend/internal/features/users/transport/http"
)

type AuthMeResponse users_transport_http.UserDTOResponse

func (h *AuthHTTPHandler) AuthMe(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	user, err := h.authService.AuthMe(ctx, authMeDomainFromDTO(r))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to authenticate user")

		return
	}

	response := AuthMeResponse(userDTOFromDomain(user))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func authMeDomainFromDTO(r *http.Request) string {
	return bearerToken(r)
}
