package routes

import (
	"spotsync/handlers"
	"spotsync/middleware"

	"github.com/labstack/echo/v4"
)

func ReservationRoutes(
	api *echo.Group,
	handler *handlers.ReservationHandler,
	jwtSecret string,
) {

	// Driver Routes
	driver := api.Group("/reservations")

	driver.Use(middleware.JWT(jwtSecret))
	driver.Use(middleware.Driver)

	// Create Reservation
	driver.POST("", handler.Create)

	// My Reservations
	driver.GET("/me", handler.MyReservations)

	// Cancel Reservation
	driver.DELETE("/:id", handler.Cancel)

	// Admin Routes
	admin := api.Group("/admin/reservations")

	admin.Use(middleware.JWT(jwtSecret))
	admin.Use(middleware.Admin)

	// Get All Reservations
	admin.GET("", handler.AllReservations)
}
