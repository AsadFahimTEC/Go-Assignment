package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// Admin middleware
func Admin(next echo.HandlerFunc) echo.HandlerFunc {

	return func(c echo.Context) error {

		role, ok := c.Get("role").(string)

		if !ok {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"success": false,
				"message": "Unauthorized",
			})
		}

		if role != "admin" {
			return c.JSON(http.StatusForbidden, map[string]interface{}{
				"success": false,
				"message": "Admin access required",
			})
		}

		return next(c)
	}
}

// Driver or Admin middleware
func Driver(next echo.HandlerFunc) echo.HandlerFunc {

	return func(c echo.Context) error {

		role, ok := c.Get("role").(string)

		if !ok {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"success": false,
				"message": "Unauthorized",
			})
		}

		if role != "driver" && role != "admin" {
			return c.JSON(http.StatusForbidden, map[string]interface{}{
				"success": false,
				"message": "Permission denied",
			})
		}

		return next(c)
	}
}
