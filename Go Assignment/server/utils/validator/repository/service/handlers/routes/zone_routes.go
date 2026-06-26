package routes

import (
	"spotsync/handlers"
	"spotsync/middleware"

	"github.com/labstack/echo/v4"
)

func ZoneRoutes(
	api *echo.Group,
	handler *handlers.ZoneHandler,
	jwtSecret string,
) {

	// Public Routes
	api.GET("/zones", handler.GetAll)
	api.GET("/zones/:id", handler.GetByID)

	// Protected Routes
	admin := api.Group("/zones")

	admin.Use(middleware.JWT(jwtSecret))
	admin.Use(middleware.Admin)

	admin.POST("", handler.Create)
	admin.PUT("/:id", handler.Update)
	admin.DELETE("/:id", handler.Delete)
}
