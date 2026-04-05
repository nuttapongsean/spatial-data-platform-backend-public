package repository

import (
	"context"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
)

// UserRepository defines DB operations for User
type UserRepository interface {
	Create(ctx context.Context, u *user.User) error
	FindByID(ctx context.Context, id string) (*user.User, error)
	FindByEmail(ctx context.Context, email string) (*user.User, error)
	FindAll(ctx context.Context) ([]user.User, error)
	Update(ctx context.Context, u *user.User) error
	Delete(ctx context.Context, id string) error
}

// UserTokenRepository defines DB operations for UserToken
type UserTokenRepository interface {
	Create(token *user.UserToken) error
	FindActiveByToken(token string) (*user.UserToken, error)
	RevokeToken(token string) error
	RevokeByUserID(ctx context.Context, userID string) error
}
