package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/response"
	userapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/api"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
	"github.com/oapi-codegen/runtime/types"
)

// CreateUser handles POST /users (CreateUser)
func (h *userHandler) CreateUser(c echo.Context) error {
	var reqBody userapi.CreateUserJSONRequestBody
	if err := c.Bind(&reqBody); err != nil {
		return response.BadRequest(c, "invalid request")
	}

	// Map generated type to domain params
	input := user.CreateUserParams{
		Name:     reqBody.Name,
		Email:    string(reqBody.Email),
		Password: reqBody.Password,
	}

	res, err := h.uc.CreateUser(c.Request().Context(), input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, userapi.User{
		Id:    &res.ID,
		Name:  &res.Name,
		Email: (*types.Email)(&res.Email),
	})
}
