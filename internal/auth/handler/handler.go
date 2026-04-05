package handler

import (
	"net/http"

	"strings"

	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/auth"
	authapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/auth/api"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/auth/usecase"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/request"
	"github.com/oapi-codegen/runtime/types"
)

type authHandler struct {
	uc usecase.AuthUsecase
}

func NewHandler(uc usecase.AuthUsecase) authapi.ServerInterface {
	return &authHandler{
		uc: uc,
	}
}

func RegisterAuthRoutes(g *echo.Group, handler authapi.ServerInterface) {
	authapi.RegisterHandlers(g, handler)
}

func (h *authHandler) Login(ctx echo.Context) error {
	var req authapi.LoginRequest

	if err := request.BindAndValidate(ctx, &req); err != nil {
		return err
	}

	params := auth.LoginParams{
		Email:    string(req.Email),
		Password: req.Password,
	}

	result, err := h.uc.Login(ctx.Request().Context(), params)
	if err != nil {
		return ctx.JSON(http.StatusUnauthorized, echo.Map{"message": err.Error(), "status": false})
	}

	return ctx.JSON(http.StatusOK, authapi.LoginResultResponse{
		Status:  &([]bool{true}[0]),
		Message: &([]string{"Login successful"}[0]),
		Data: &authapi.LoginResponse{
			Id:    &result.ID,
			Name:  &result.Name,
			Email: (*types.Email)(&result.Email),
			Token: &result.Token,
		},
	})
}

func (h *authHandler) ResetPassword(ctx echo.Context) error {
	var req authapi.ResetPasswordRequest
	if err := request.BindAndValidate(ctx, &req); err != nil {
		return err
	}

	params := auth.ResetPasswordParams{
		Email: string(req.Email),
	}

	result, err := h.uc.ResetPassword(ctx.Request().Context(), params)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": err.Error(), "status": false})
	}

	return ctx.JSON(http.StatusOK, authapi.ResetPasswordResponse{
		Status:  &result.Status,
		Message: &result.Message,
	})
}

func (h *authHandler) Logout(ctx echo.Context) error {
	authHeader := ctx.Request().Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")

	if token == "" {
		return ctx.JSON(http.StatusUnauthorized, echo.Map{"message": "missing token"})
	}

	if err := h.uc.Logout(ctx.Request().Context(), token); err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": err.Error(), "status": false})
	}

	return ctx.JSON(http.StatusOK, echo.Map{
		"status":  true,
		"message": "Logout successful",
	})
}
