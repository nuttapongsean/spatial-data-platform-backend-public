package user

import (
	"time"
)

// User represents the core business entity of a system user.
type User struct {
	ID           string
	Name         string
	Email        string
	Role         string
	PasswordHash string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
	LastLogin    *time.Time
}

// UserToken represents authentication tokens issued to users.
type UserToken struct {
	ID        string
	UserID    string
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
	Revoked   bool
}
