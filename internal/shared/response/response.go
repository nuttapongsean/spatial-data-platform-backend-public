package response

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// BaseResponse defines the standard API response format
type BaseResponse struct {
	Status    bool        `json:"status,omitempty"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	ErrorCode int64       `json:"error_code,omitempty"`
}

// Success returns a 200 OK response with data
func Success(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusOK, BaseResponse{
		Status:  true,
		Message: "SUCCESS",
		Data:    data,
	})
}

// BadRequest returns a 400 Bad Request response with a custom message
func BadRequest(c echo.Context, msg string) error {
	return c.JSON(http.StatusBadRequest, BaseResponse{
		Message: msg,
	})
}

// NotFound returns a 404 Not Found response with a custom message
func NotFound(c echo.Context, msg string) error {
	return c.JSON(http.StatusNotFound, BaseResponse{
		Message: msg,
	})
}

// InternalError returns a 500 Internal Server Error response with a custom message
func InternalError(c echo.Context, msg string) error {
	return c.JSON(http.StatusInternalServerError, BaseResponse{
		Message: msg,
	})
}

// NoContent returns a 204 No Content response (no body)
func NoContent(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}
