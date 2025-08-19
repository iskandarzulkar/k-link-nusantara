package response

import (
	"github.com/labstack/echo/v4"
)

type ErrorResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type SuccessResponse struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func ResponseError(c echo.Context, code int, message string) error {
	res := ErrorResponse{
		Status:  false,
		Message: message,
	}
	return c.JSON(code, res)
}

func ResponseSuccess(c echo.Context, code int, message string, data interface{}) error {
	res := SuccessResponse{
		Status:  true,
		Message: message,
		Data:    data,
	}
	return c.JSON(code, res)
}
