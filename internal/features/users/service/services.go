package users_service

import (
	"context"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

type UsersService struct {
	usersRepository UsersRepository
}

type CreateUserCommand struct {
	Name     string
	Email    string
	Password string
}

type UsersRepository interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)

	GetUsers(
		ctx context.Context,
		limit *int,
		offset *int,
		filters domain.UserFilters,
		sort domain.UserSort,
	) ([]domain.User, int, error)

	GetUser(
		ctx context.Context,
		id int,
	) (domain.User, error)

	GetUserByEmail(
		ctx context.Context,
		email string,
	) (domain.User, error)

	DeleteUser(
		ctx context.Context,
		id int,
	) error

	PatchUser(
		ctx context.Context,
		id int,
		user domain.User,
	) (domain.User, error)
}

func NewUsersService(
	usersRepository UsersRepository,
) *UsersService {
	return &UsersService{
		usersRepository: usersRepository,
	}
}
