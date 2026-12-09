package users_transport_http

import (
	"fmt"
	"net/http"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_request "github.com/Planshger/chronos-backend/internal/core/transport/http/request"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	core_http_types "github.com/Planshger/chronos-backend/internal/core/transport/http/types"
	core_http_utils "github.com/Planshger/chronos-backend/internal/core/transport/http/utils"
)

type PatchUserRequest struct {
	Name   core_http_types.Nullable[string]            `json:"name"`
	Email  core_http_types.Nullable[string]            `json:"email"`
	Plan   core_http_types.Nullable[domain.NotPlan]    `json:"plan"`
	Status core_http_types.Nullable[domain.UserStatus] `json:"status"`
}

func (r *PatchUserRequest) Validate() error {
	if r.Name.Set {
		if r.Name.Value == nil {
			return fmt.Errorf("Name: cannot be NULL")
		}

		nameLen := len([]rune(*r.Name.Value))
		if nameLen < 3 || nameLen > 100 {
			return fmt.Errorf("Name: length must be between 3 and 100 characters")
		}
	}

	if r.Email.Set {
		if r.Email.Value == nil {
			return fmt.Errorf("Email: cannot be NULL")
		}

		emailLen := len([]rune(*r.Email.Value))
		if emailLen > 255 {
			return fmt.Errorf("Email: length must not exceed 255 characters")
		}
	}

	if r.Plan.Set {
		if r.Plan.Value != nil {
			planLen := len([]rune(*r.Plan.Value))
			if planLen > 100 {
				return fmt.Errorf("Plan: length must not exceed 100 characters")
			}
		} else {
			return fmt.Errorf("Plan: cannot be NULL")
		}
	}

	if r.Status.Set {
		if r.Status.Value == nil {
			return fmt.Errorf("Status: cannot be NULL")
		}
	}

	return nil
}

type PatchUserDTOResponse UserDTOResponse

func (h *UsersHTTPHandler) PatchUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, err := core_http_utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get userID path value",
		)
		return
	}

	var request PatchUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to decode and validate HTTP request",
		)

		return
	}

	userPatch := userPatchFromRequest(request)

	userDomain, err := h.usersService.PatchUser(ctx, userID, userPatch)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to patch user",
		)
		return
	}

	response := PatchUserDTOResponse(userDTOFromDomain(userDomain))

	responseHandler.JSONResponse(response, http.StatusOK)

	log.Debug(
		fmt.Sprintf(
			"PatchUserRequest fields:\nName: '%v'\nEmail: '%v'\nPlan: '%v'\nStatus: '%v'",
			request.Name,
			request.Email,
			request.Plan,
			request.Status,
		),
	)

	rw.WriteHeader(http.StatusOK)
}

func userPatchFromRequest(request PatchUserRequest) domain.UserPatch {
	return domain.UserPatch{
		Name:   request.Name.ToDomain(),
		Email:  request.Email.ToDomain(),
		Plan:   request.Plan.ToDomain(),
		Status: request.Status.ToDomain(),
	}
}
