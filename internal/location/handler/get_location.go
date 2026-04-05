package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/response"
)

// GetLocationById handles requests to retrieve a single location.
func (h *LocationHandler) GetLocationById(c echo.Context, id string) error {
	result, err := h.uc.GetLocation(c.Request().Context(), id)
	if err != nil {
		return response.NotFound(c, "location not found")
	}

	return response.Success(c, mapLocationToAPI(result))
}
