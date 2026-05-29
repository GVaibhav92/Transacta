package domain

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleMerchant Role = "merchant"
	RoleAdmin    Role = "admin"
)

func (r Role) IsValid() bool {
	return r == RoleMerchant || r == RoleAdmin
}

func (r Role) String() string {
	return string(r)
}

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Role         Role
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (u *User) IsMerchant() bool {
	return u.Role == RoleMerchant
}

func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

func (u *User) CanAccess(ownerID uuid.UUID) bool {
	return u.ID == ownerID || u.IsAdmin()
}
