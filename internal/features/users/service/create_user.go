package users_service

import (
	"context"
	"fmt"
	"strings"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

func (s *UsersService) CreateUser(
	ctx context.Context,
	command CreateUserCommand,
) (domain.User, error) {
	if len([]rune(command.Password)) < 8 {
		return domain.User{}, fmt.Errorf(
			"password must contain at least 8 characters: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if len([]byte(command.Password)) > 72 {
		return domain.User{}, fmt.Errorf(
			"password must not exceed 72 bytes: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(command.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}

	user := domain.NewUserUninitialized(
		command.Name,
		strings.ToLower(strings.TrimSpace(command.Email)),
		string(passwordHash),
	)

	if err := user.Validate(); err != nil {
		return domain.User{}, fmt.Errorf("validate user domain: %w", err)
	}

	user, err = s.usersRepository.CreateUser(ctx, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}
