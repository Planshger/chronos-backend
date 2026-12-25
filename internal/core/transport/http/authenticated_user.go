package core_http

import (
	"context"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

type authenticatedUserContextKey struct{}

func WithAuthenticatedUser(ctx context.Context, user domain.User) context.Context {
	return context.WithValue(ctx, authenticatedUserContextKey{}, user)
}

func AuthenticatedUserFromContext(ctx context.Context) (domain.User, bool) {
	user, ok := ctx.Value(authenticatedUserContextKey{}).(domain.User)
	return user, ok
}
