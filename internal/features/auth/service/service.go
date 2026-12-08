package auth_service

import (
	"context"
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	users_service "github.com/Planshger/chronos-backend/internal/features/users/service"
)

type UsersService interface {
	CreateUser(
		ctx context.Context,
		command users_service.CreateUserCommand,
	) (domain.User, error)

	GetUser(ctx context.Context, id int) (domain.User, error)

	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
}

type AuthRepository interface {
	CreateRefreshToken(
		ctx context.Context,
		userID int,
		tokenHash []byte,
		expiresAt time.Time,
	) error

	RotateRefreshToken(
		ctx context.Context,
		tokenHash []byte,
		nextTokenHash []byte,
		expiresAt time.Time,
	) (int, error)

	RevokeRefreshToken(ctx context.Context, tokenHash []byte) error
}

type AuthService struct {
	usersService   UsersService
	authRepository AuthRepository
	config         Config
}

type RegisterCommand struct {
	Name     string
	Email    string
	Password string
}

type LoginCommand struct {
	Email    string
	Password string
}

func NewAuthService(
	usersService UsersService,
	authRepository AuthRepository,
	config Config,
) *AuthService {
	return &AuthService{
		usersService:   usersService,
		authRepository: authRepository,
		config:         config,
	}
}
