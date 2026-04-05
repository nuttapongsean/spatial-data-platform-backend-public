package middleware

import (
	"strings"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

type CORSMiddleware struct {
	allowOrigins string
}

func NewCORSMiddleware(allowOrigins string) *CORSMiddleware {
	return &CORSMiddleware{
		allowOrigins: allowOrigins,
	}
}

func (m *CORSMiddleware) MiddlewareFunc() echo.MiddlewareFunc {
	return echoMiddleware.CORSWithConfig(
		echoMiddleware.CORSConfig{
			AllowOrigins: strings.Split(m.allowOrigins, ","),
			AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders: []string{
				"Origin",
				"Content-Type",
				"Accept",
				"Authorization",
			},
			AllowCredentials: true,
		})
}
