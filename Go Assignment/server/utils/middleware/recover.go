package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/labstack/echo/v4"
)

func Recover(next echo.HandlerFunc) echo.HandlerFunc {

	return func(c echo.Context) error {

		defer func() {

			if r := recover(); r != nil {

				debug.PrintStack()

				_ = c.JSON(
					http.StatusInternalServerError,
					map[string]interface{}{
						"success": false,
						"message": "Internal Server Error",
					},
				)

			}

		}()

		return next(c)
	}
}
