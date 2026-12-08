package users_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_http_response "github.com/Planshger/chronos-backend/internal/core/transport/http/response"
	core_http_utils "github.com/Planshger/chronos-backend/internal/core/transport/http/utils"
)

type GetUsersResponse struct {
	Meta  PaginationMeta    `json:"meta"`
	Items []UserDTOResponse `json:"items"`
}

type PaginationMeta struct {
	TotalItems     int `json:"total_items"`
	TotalPages     int `json:"total_pages"`
	CurrentPage    int `json:"current_page"`
	PerPage        int `json:"per_page"`
	RemainingCount int `json:"remaining_count"`
}

func (h *UsersHTTPHandler) GetUsers(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	limit, offset, err := getLimitOffsetQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get 'limit'/'offset' query param",
		)

		return
	}

	userDomains, totalItems, err := h.usersService.GetUsers(ctx, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get users",
		)

		return
	}

	response := GetUsersResponse{
		Meta:  paginationMeta(totalItems, len(userDomains), limit, offset),
		Items: usersDTOFromDomains(userDomains),
	}

	responseHandler.JSONResponse(response, http.StatusOK)
}

func paginationMeta(totalItems, itemCount int, limit, offset *int) PaginationMeta {
	perPage := totalItems
	if limit != nil {
		perPage = *limit
	}

	offsetValue := 0
	if offset != nil {
		offsetValue = *offset
	}

	meta := PaginationMeta{
		TotalItems:  totalItems,
		CurrentPage: 1,
		PerPage:     perPage,
	}

	if perPage > 0 {
		meta.TotalPages = totalItems / perPage
		if totalItems%perPage != 0 {
			meta.TotalPages++
		}
		meta.CurrentPage = offsetValue/perPage + 1
	}

	if offsetValue < totalItems {
		meta.RemainingCount = totalItems - offsetValue - itemCount
		if meta.RemainingCount < 0 {
			meta.RemainingCount = 0
		}
	}

	return meta
}

func getLimitOffsetQueryParams(r *http.Request) (*int, *int, error) {
	limit, err := core_http_utils.GetIntQueryParam(r, "limit")
	if err != nil {
		return nil, nil, fmt.Errorf("get 'limit' query param: %w", err)
	}

	offset, err := core_http_utils.GetIntQueryParam(r, "offset")
	if err != nil {
		return nil, nil, fmt.Errorf("get 'offset' query param: %w", err)
	}

	return limit, offset, nil
}
