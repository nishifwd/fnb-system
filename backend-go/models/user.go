package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

const (
	RoleOwner   = "owner"
	RoleManager = "manager"
	RoleWaiter  = "waiter"
	RoleKitchen = "kitchen"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"-"`
	Password        string     `json:"-"`
	Role            string     `json:"role"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"-"`
	UpdatedAt       time.Time  `json:"-"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) CanManageWorkspace() bool {
	return u.Role == RoleOwner || u.Role == RoleManager
}

func ManageWorkspace() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanManageWorkspace())
	}
}

func ManageStaff() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RoleOwner)
	}
}

func PlaceOrders() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RoleOwner || user.Role == RoleManager || user.Role == RoleWaiter)
	}
}

func WorkKitchen() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RoleOwner || user.Role == RoleManager || user.Role == RoleKitchen)
	}
}

// ManageHR may read and change sensitive HR data (pay, IC number, bank details). Owner only for now.
func ManageHR() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == RoleOwner)
	}
}

// ApproveHR may see the employee list without sensitive fields and, in later phases, approve rosters and leave.
func ApproveHR() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanManageWorkspace())
	}
}
