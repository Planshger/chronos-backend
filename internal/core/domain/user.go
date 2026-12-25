package domain

import (
	"fmt"
	"net/mail"
	"time"

	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
)

type Role string

type NotPlan string

const (
	PlanNot NotPlan = "Нет"
)

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type UserStatus string

const (
	UserStatusActive         UserStatus = "Активен"
	UserStatusBlocked        UserStatus = "Заблокирован"
	UserStatusPendingPayment UserStatus = "Ожидание оплаты"
	UserStatusNotActive      UserStatus = "Не активен"
)

type User struct {
	ID      int
	Version int64

	Name           string
	Email          string
	PasswordHash   string
	Role           Role
	Plan           NotPlan
	Status         UserStatus
	TelegramLinked bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type UserFilters struct {
	Role   *Role
	Plan   *NotPlan
	Status *UserStatus
	Name   *string
	Email  *string
}

type UserSortField string

const (
	UserSortFieldName   UserSortField = "name"
	UserSortFieldEmail  UserSortField = "email"
	UserSortFieldPlan   UserSortField = "plan"
	UserSortFieldStatus UserSortField = "status"
	UserSortFieldRole   UserSortField = "role"
)

type UserSort struct {
	Field      UserSortField
	Descending bool
}

func NewUser(
	id int,
	version int64,
	name string,
	email string,
	passwordHash string,
	role Role,
	plan NotPlan,
	status UserStatus,
	createdAt time.Time,
	updatedAt time.Time,
) User {
	return User{
		ID:           id,
		Version:      version,
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		Plan:         plan,
		Status:       status,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}
}

func NewUserUninitialized(
	name string,
	email string,
	passwordHash string,
) User {
	return NewUser(
		UninitializedID,
		UninitializedVersion,
		name,
		email,
		passwordHash,
		RoleUser,
		PlanNot,
		UserStatusPendingPayment,
		time.Time{},
		time.Time{},
	)
}

func (u *User) Validate() error {
	nameLength := len([]rune(u.Name))

	if nameLength < 3 || nameLength > 100 {
		return fmt.Errorf(
			"invalid Name len: %d: %w",
			nameLength,
			core_errors.ErrInvalidArgument,
		)
	}

	emailLength := len([]rune(u.Email))

	if emailLength == 0 || emailLength > 255 {
		return fmt.Errorf("invalid Email length: %w", core_errors.ErrInvalidArgument)
	}

	email, err := mail.ParseAddress(u.Email)
	if err != nil || email.Address != u.Email {
		return fmt.Errorf("invalid Email format: %w", core_errors.ErrInvalidArgument)
	}

	passwordHashLength := len([]rune(u.PasswordHash))

	if passwordHashLength == 0 || passwordHashLength > 255 {
		return fmt.Errorf("invalid PasswordHash: %w", core_errors.ErrInvalidArgument)
	}

	if u.Role != "" && u.Role != RoleUser && u.Role != RoleAdmin {
		return fmt.Errorf("invalid Role: %w", core_errors.ErrInvalidArgument)
	}

	if u.Plan != "" && u.Plan != PlanNot {
		planLength := len([]rune(u.Plan))

		if planLength > 30 {
			return fmt.Errorf("invalid Plan: %w", core_errors.ErrInvalidArgument)
		}
	}

	if u.Status != UserStatusActive &&
		u.Status != UserStatusBlocked &&
		u.Status != UserStatusPendingPayment &&
		u.Status != UserStatusNotActive {
		return fmt.Errorf("invalid Status: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}

type UserPatch struct {
	Name   Nulladle[string]
	Email  Nulladle[string]
	Plan   Nulladle[NotPlan]
	Status Nulladle[UserStatus]
}

func (p *UserPatch) Validate() error {
	if p.Name.Set && p.Name.Value == nil {
		return fmt.Errorf(
			"Name can't be patched to NULL: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if p.Email.Set && p.Email.Value == nil {
		return fmt.Errorf(
			"Email can't be patched to NULL: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if p.Status.Set && p.Status.Value == nil {
		return fmt.Errorf(
			"Status can't be patched to NULL: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}

func (u *User) ApplyPatch(patch UserPatch) error {
	if err := patch.Validate(); err != nil {
		return fmt.Errorf("validate user patch: %w", err)
	}

	tmp := *u

	if patch.Name.Set {
		tmp.Name = *patch.Name.Value
	}

	if patch.Email.Set {
		tmp.Email = *patch.Email.Value
	}

	if patch.Plan.Set {
		tmp.Plan = *patch.Plan.Value
	}

	if patch.Status.Set {
		tmp.Status = *patch.Status.Value
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("validate patched user: %w", err)
	}

	*u = tmp

	return nil
}
