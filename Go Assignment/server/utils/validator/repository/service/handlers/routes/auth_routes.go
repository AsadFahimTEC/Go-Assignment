package routes

import (
	"spotsync/handlers"

	"github.com/labstack/echo/v4"
)

func AuthRoutes(
	api *echo.Group,
	authHandler *handlers.AuthHandler,
) {

	auth := api.Group("/auth")

	auth.POST("/register", authHandler.Register)

	auth.POST("/login", authHandler.Login)
}
