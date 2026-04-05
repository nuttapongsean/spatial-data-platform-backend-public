package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/jwt"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/repository"
)

type SkipRoute struct {
	Method string
	Path   string
}

// JWTAuthMiddleware handles JWT authentication for Echo
type JWTAuthMiddleware struct {
	jwtService jwt.JWTService
	tokenRepo  repository.UserTokenRepository
	// skipPaths: map of "METHOD:PATH" or just "PATH"
	skipPaths []SkipRoute
}

// NewJWTAuthMiddleware creates a new JWTAuthMiddleware instance
func NewJWTAuthMiddleware(jwtService jwt.JWTService, tokenRepo repository.UserTokenRepository, skipPaths []SkipRoute) *JWTAuthMiddleware {
	return &JWTAuthMiddleware{
		jwtService: jwtService,
		tokenRepo:  tokenRepo,
		skipPaths:  skipPaths,
	}
}

// MiddlewareFunc returns the Echo middleware function
func (m *JWTAuthMiddleware) MiddlewareFunc() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {

			if m.shouldSkip(c) {
				return next(c)
			}

			tokenStr, err := extractBearerToken(c)
			if err != nil {
				return err
			}

			claims, err := m.verifyToken(tokenStr)
			if err != nil {
				return err
			}

			if err := m.ensureTokenActive(tokenStr); err != nil {
				return err
			}

			setAuthContext(c, claims, tokenStr)

			return next(c)
		}
	}
}

func (m *JWTAuthMiddleware) shouldSkip(c echo.Context) bool {
	path := c.Path()
	method := c.Request().Method

	if strings.HasPrefix(path, "/docs") {
		return true
	}

	for _, r := range m.skipPaths {
		if r.Method == method && r.Path == path {
			return true
		}
	}

	return false
}

func extractBearerToken(c echo.Context) (string, error) {
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return "", echo.NewHTTPError(http.StatusUnauthorized, "missing authorization header")
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return "", echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization header format")
	}

	return parts[1], nil
}

func (m *JWTAuthMiddleware) verifyToken(tokenStr string) (map[string]interface{}, error) {
	claims, err := m.jwtService.VerifyToken(tokenStr)
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
	}
	return claims, nil
}

func (m *JWTAuthMiddleware) ensureTokenActive(tokenStr string) error {
	userToken, err := m.tokenRepo.FindActiveByToken(tokenStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to validate token")
	}

	if userToken == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "token revoked or expired")
	}

	return nil
}

func setAuthContext(c echo.Context, claims map[string]interface{}, token string) {
	c.Set("user_id", claims["user_id"])
	c.Set("user_email", claims["email"])
	c.Set("user_role", claims["role"])
	c.Set("token", token)
}
