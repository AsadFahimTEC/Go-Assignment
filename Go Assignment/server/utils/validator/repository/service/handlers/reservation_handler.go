package handlers

import (
	"net/http"
	"strconv"

	"spotsync/service"
	"spotsync/utils"

	"github.com/labstack/echo/v4"
)

type ReservationHandler struct {
	Service *service.ReservationService
}

func NewReservationHandler(service *service.ReservationService) *ReservationHandler {
	return &ReservationHandler{
		Service: service,
	}
}

// POST /api/v1/reservations
func (h *ReservationHandler) Create(c echo.Context) error {

	var req service.CreateReservationRequest

	if err := c.Bind(&req); err != nil {

		return utils.Error(
			c,
			http.StatusBadRequest,
			"Invalid request body",
			err.Error(),
		)

	}

	userID, ok := c.Get("userID").(uint)

	if !ok {

		return utils.Error(
			c,
			http.StatusUnauthorized,
			"Unauthorized",
			nil,
		)

	}

	if err := h.Service.Create(userID, req); err != nil {

		if err.Error() == "parking zone is full" {

			return utils.Error(
				c,
				http.StatusConflict,
				err.Error(),
				nil,
			)

		}

		return utils.Error(
			c,
			http.StatusBadRequest,
			err.Error(),
			nil,
		)

	}

	return utils.Success(
		c,
		http.StatusCreated,
		"Reservation created successfully",
		nil,
	)
}

// GET /api/v1/reservations/me
func (h *ReservationHandler) MyReservations(c echo.Context) error {

	userID, ok := c.Get("userID").(uint)

	if !ok {

		return utils.Error(
			c,
			http.StatusUnauthorized,
			"Unauthorized",
			nil,
		)

	}

	data, err := h.Service.MyReservations(userID)

	if err != nil {

		return utils.Error(
			c,
			http.StatusInternalServerError,
			err.Error(),
			nil,
		)

	}

	return utils.Success(
		c,
		http.StatusOK,
		"My reservations fetched successfully",
		data,
	)
}

// GET /api/v1/reservations
// Admin Only
func (h *ReservationHandler) AllReservations(c echo.Context) error {

	data, err := h.Service.AllReservations()

	if err != nil {

		return utils.Error(
			c,
			http.StatusInternalServerError,
			err.Error(),
			nil,
		)

	}

	return utils.Success(
		c,
		http.StatusOK,
		"Reservations fetched successfully",
		data,
	)
}

// DELETE /api/v1/reservations/:id
func (h *ReservationHandler) Cancel(c echo.Context) error {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		return utils.Error(
			c,
			http.StatusBadRequest,
			"Invalid reservation id",
			nil,
		)

	}

	if err := h.Service.Cancel(uint(id)); err != nil {

		return utils.Error(
			c,
			http.StatusBadRequest,
			err.Error(),
			nil,
		)

	}

	return utils.Success(
		c,
		http.StatusOK,
		"Reservation cancelled successfully",
		nil,
	)
}
