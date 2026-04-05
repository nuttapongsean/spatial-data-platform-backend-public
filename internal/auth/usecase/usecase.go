package usecase

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/auth"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/jwt"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase interface {
	Login(ctx context.Context, input auth.LoginParams) (*auth.AuthResult, error)
	Logout(ctx context.Context, token string) error
	ResetPassword(ctx context.Context, input auth.ResetPasswordParams) (*auth.AuthStatus, error)
}

type authUsecase struct {
	userRepo      repository.UserRepository
	userTokenRepo repository.UserTokenRepository
	jwtService    jwt.JWTService
}

func NewAuthUsecase(userRepo repository.UserRepository, userTokenRepo repository.UserTokenRepository, jwtService jwt.JWTService) AuthUsecase {
	return &authUsecase{
		userRepo:      userRepo,
		userTokenRepo: userTokenRepo,
		jwtService:    jwtService,
	}
}

func (u *authUsecase) Login(ctx context.Context, input auth.LoginParams) (*auth.AuthResult, error) {
	log.Printf("[Login] Attempt for email: %s", input.Email)

	userEntity, err := u.userRepo.FindByEmail(ctx, input.Email)
	if err != nil || userEntity == nil {
		log.Printf("[Login] User not found or error: %v", err)
		return nil, errors.New("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword([]byte(userEntity.PasswordHash), []byte(input.Password))
	if err != nil {
		log.Printf("[Login] Password mismatch for user: %s", userEntity.ID)
		return nil, errors.New("invalid credentials")
	}

	claims := map[string]interface{}{
		"user_id": userEntity.ID,
		"email":   userEntity.Email,
		"role":    userEntity.Role,
	}
	token, err := u.jwtService.GenerateToken(claims)
	if err != nil {
		log.Printf("[Login] Token generation failed: %v", err)
		return nil, errors.New("failed to generate token")
	}

	now := time.Now()
	userEntity.LastLogin = &now
	_ = u.userRepo.Update(ctx, userEntity)

	// Session persistence (Login handling)
	userToken := &user.UserToken{
		UserID:    userEntity.ID,
		Token:     token,
		ExpiresAt: now.Add(24 * time.Hour), // Example: 24h session
		CreatedAt: now,
		Revoked:   false,
	}

	if err := u.userTokenRepo.Create(userToken); err != nil {
		log.Printf("[Login] Failed to save session for user: %s, error: %v", userEntity.ID, err)
		return nil, errors.New("failed to save session")
	}

	log.Printf("[Login] Successful for user: %s", userEntity.ID)
	return &auth.AuthResult{
		ID:    userEntity.ID,
		Name:  userEntity.Name,
		Email: userEntity.Email,
		Token: token,
	}, nil
}

func (u *authUsecase) Logout(ctx context.Context, token string) error {
	log.Printf("[Logout] Attempt with token: %s", token[:10]+"...")
	if err := u.userTokenRepo.RevokeToken(token); err != nil {
		log.Printf("[Logout] Failed to revoke token: %v", err)
		return errors.New("failed to logout")
	}
	log.Printf("[Logout] Successful")
	return nil
}

func (u *authUsecase) ResetPassword(ctx context.Context, input auth.ResetPasswordParams) (*auth.AuthStatus, error) {
	// For now, just check if user exists and return success (stub)
	userEntity, err := u.userRepo.FindByEmail(ctx, input.Email)
	if err != nil || userEntity == nil {
		return nil, errors.New("user not found")
	}

	// In real application, send reset email here
	return &auth.AuthStatus{
		Status:  true,
		Message: "Password reset instructions sent to email",
	}, nil
}
