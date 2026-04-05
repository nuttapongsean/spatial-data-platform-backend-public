package request

import (
	"log"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

var validate = validator.New()

// BindAndValidate binds the request payload to the interface and validates using struct tags.
func BindAndValidate(c echo.Context, i interface{}) error {
	if err := c.Bind(i); err != nil {
		log.Printf("[Request] Bind error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request format")
	}

	if err := validate.Struct(i); err != nil {
		log.Printf("[Request] Validation error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return nil
}
