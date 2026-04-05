package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/response"
	userapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/api"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
	"github.com/oapi-codegen/runtime/types"
)

// UpdateUser handles PUT /users/:id
func (h *userHandler) UpdateUser(c echo.Context, id string) error {
	var reqBody userapi.UpdateUserJSONRequestBody
	if err := c.Bind(&reqBody); err != nil {
		return response.BadRequest(c, "invalid request")
	}

	// Map generated type to domain params
	input := user.UpdateUserParams{
		Name: reqBody.Name,
	}
	if reqBody.Email != nil {
		e := string(*reqBody.Email)
		input.Email = &e
	}

	res, err := h.uc.UpdateUser(c.Request().Context(), id, input)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, userapi.User{
		Id:    &res.ID,
		Name:  &res.Name,
		Email: (*types.Email)(&res.Email),
	})
}
