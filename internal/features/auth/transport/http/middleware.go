package auth_transport_http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_auth "github.com/Planshger/chronos-backend/internal/core/transport/http"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
)

func authenticatedUserFromContext(ctx context.Context) (domain.User, bool) {
	return core_http_auth.AuthenticatedUserFromContext(ctx)
}

func (h *AuthHTTPHandler) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return h.Authenticate(func(rw http.ResponseWriter, r *http.Request) {
		user, ok := authenticatedUserFromContext(r.Context())
		if !ok || user.Role != domain.RoleAdmin {
			response := core_http_response.NewHTTPResponseHandler(
				core_logger.FromContext(r.Context()),
				rw,
			)
			response.ErrorResponse(core_errors.ErrForbidden, "administrator access required")
			return
		}

		next(rw, r)
	})
}

func (h *AuthHTTPHandler) RequireOwnerOrAdmin(next http.HandlerFunc) http.HandlerFunc {
	return h.Authenticate(func(rw http.ResponseWriter, r *http.Request) {
		user, ok := authenticatedUserFromContext(r.Context())
		log := core_logger.FromContext(r.Context())
		if !ok {
			response := core_http_response.NewHTTPResponseHandler(log, rw)
			response.ErrorResponse(core_errors.ErrUnauthorized, "authentication required")

			return
		}

		requestedUserID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			response := core_http_response.NewHTTPResponseHandler(log, rw)
			response.ErrorResponse(core_errors.ErrInvalidArgument, "invalid user id")

			return
		}

		if user.Role != domain.RoleAdmin && user.ID != requestedUserID {
			response := core_http_response.NewHTTPResponseHandler(log, rw)
			response.ErrorResponse(core_errors.ErrForbidden, "access to this user is forbidden")

			return
		}

		next(rw, r)
	})
}

func (h *AuthHTTPHandler) RequireTasksOwnerOrAdmin(next http.HandlerFunc) http.HandlerFunc {
	return h.Authenticate(func(rw http.ResponseWriter, r *http.Request) {
		user, ok := authenticatedUserFromContext(r.Context())
		log := core_logger.FromContext(r.Context())
		if !ok {
			response := core_http_response.NewHTTPResponseHandler(log, rw)
			response.ErrorResponse(core_errors.ErrUnauthorized, "authentication required")
			return
		}

		requestedUserID, err := taskRequestUserID(r)
		if err != nil {
			response := core_http_response.NewHTTPResponseHandler(log, rw)
			response.ErrorResponse(err, "failed to get task user id")
			return
		}

		if user.Role != domain.RoleAdmin && user.ID != requestedUserID {
			response := core_http_response.NewHTTPResponseHandler(log, rw)
			response.ErrorResponse(core_errors.ErrForbidden, "access to these tasks is forbidden")
			return
		}

		next(rw, r)
	})
}

func taskRequestUserID(r *http.Request) (int, error) {
	value := ""
	if r.Method == http.MethodGet {
		value = r.URL.Query().Get("userId")
	}
	if value == "" {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return 0, fmt.Errorf("read request body: %w", err)
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		var request struct {
			UserID *int `json:"userId"`
		}
		if err := json.Unmarshal(body, &request); err != nil {
			return 0, fmt.Errorf("decode userId: %v: %w", err, core_errors.ErrInvalidArgument)
		}
		if request.UserID == nil {
			return 0, fmt.Errorf("userId is required: %w", core_errors.ErrInvalidArgument)
		}
		return *request.UserID, nil
	}

	userID, err := strconv.Atoi(value)
	if err != nil || userID < 1 {
		return 0, fmt.Errorf("userId must be a positive integer: %w", core_errors.ErrInvalidArgument)
	}
	return userID, nil
}

func (h *AuthHTTPHandler) Authenticate(next http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		user, err := h.authService.AuthMe(r.Context(), bearerToken(r))
		if err != nil {
			response := core_http_response.NewHTTPResponseHandler(
				core_logger.FromContext(r.Context()),
				rw,
			)
			response.ErrorResponse(err, "failed to authenticate request")
			return
		}

		ctx := core_http_auth.WithAuthenticatedUser(r.Context(), user)
		next(rw, r.WithContext(ctx))
	}
}

func bearerToken(r *http.Request) string {
	fields := strings.Fields(r.Header.Get("Authorization"))
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return ""
	}

	return fields[1]
}
