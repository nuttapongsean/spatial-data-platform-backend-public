package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/response"
)

// DeleteLocation handles requests to remove a location.
func (h *LocationHandler) DeleteLocation(c echo.Context, id string) error {
	if err := h.uc.DeleteLocation(c.Request().Context(), id); err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.Success(c, nil)
}
