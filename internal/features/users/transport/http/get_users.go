package users_transport_http

import (
	"fmt"
	"net/http"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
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
			"failed to get pagination query params",
		)

		return
	}

	filters := getUserFiltersQueryParams(r)
	sort, err := getUserSortQueryParam(r)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get 'sortBy' query param",
		)

		return
	}

	userDomains, totalItems, err := h.usersService.GetUsers(ctx, limit, offset, filters, sort)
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

	page, err := core_http_utils.GetIntQueryParam(r, "page")
	if err != nil {
		return nil, nil, fmt.Errorf("get 'page' query param: %w", err)
	}

	if page != nil {
		if offset != nil {
			return nil, nil, fmt.Errorf(
				"'page' and 'offset' cannot be used together: %w",
				core_errors.ErrInvalidArgument,
			)
		}
		if *page < 1 || limit == nil || *limit < 1 {
			return nil, nil, fmt.Errorf(
				"'page' requires a positive 'limit' and must be positive: %w",
				core_errors.ErrInvalidArgument,
			)
		}

		maxInt := int(^uint(0) >> 1)
		if *page-1 > maxInt / *limit {
			return nil, nil, fmt.Errorf(
				"'page' and 'limit' result in an invalid offset: %w",
				core_errors.ErrInvalidArgument,
			)
		}

		offsetValue := (*page - 1) * *limit
		offset = &offsetValue
	}

	return limit, offset, nil
}

func getUserFiltersQueryParams(r *http.Request) domain.UserFilters {
	query := r.URL.Query()
	filters := domain.UserFilters{}

	if role := query.Get("role"); role != "" {
		value := domain.Role(role)
		filters.Role = &value
	}

	if plan := query.Get("plan"); plan != "" {
		value := domain.NotPlan(plan)
		filters.Plan = &value
	}

	if status := query.Get("status"); status != "" {
		value := domain.UserStatus(status)
		filters.Status = &value
	}

	if name := query.Get("name"); name != "" {
		filters.Name = &name
	}

	if email := query.Get("email"); email != "" {
		filters.Email = &email
	}

	return filters
}

func getUserSortQueryParam(r *http.Request) (domain.UserSort, error) {
	value := r.URL.Query().Get("sortBy")
	if value == "" {
		return domain.UserSort{}, nil
	}

	sort := domain.UserSort{}
	if value[0] == '-' {
		sort.Descending = true
		value = value[1:]
	}

	sort.Field = domain.UserSortField(value)
	switch sort.Field {
	case domain.UserSortFieldName, domain.UserSortFieldEmail,
		domain.UserSortFieldPlan, domain.UserSortFieldStatus, domain.UserSortFieldRole:
		return sort, nil
	default:
		return domain.UserSort{}, fmt.Errorf(
			"unsupported sort field %q: %w",
			value,
			core_errors.ErrInvalidArgument,
		)
	}
}
