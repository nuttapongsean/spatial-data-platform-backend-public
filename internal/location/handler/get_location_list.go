package handler

import (
	"github.com/labstack/echo/v4"
	locationapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/location/api"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/response"
)

// GetLocations handles requests to list all locations.
func (h *LocationHandler) GetLocations(c echo.Context) error {
	results, err := h.uc.ListLocations(c.Request().Context())
	if err != nil {
		return response.InternalError(c, err.Error())
	}

	apiLocations := make([]locationapi.Location, len(results))
	for i, r := range results {
		apiLocations[i] = mapLocationToAPI(&r)
	}

	return response.Success(c, apiLocations)
}
