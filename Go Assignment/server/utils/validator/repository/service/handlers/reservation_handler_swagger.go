package handlers

import (
	"spotsync/dto"

	"github.com/labstack/echo/v4"
)

// Create Reservation godoc
//
//	@Summary		Create Reservation
//	@Description	Create a new parking reservation
//	@Tags			Reservations
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		dto.CreateReservationRequest	true	"Reservation Request"
//	@Success		201		{object}	map[string]interface{}
//	@Failure		400		{object}	map[string]interface{}
//	@Failure		401		{object}	map[string]interface{}
//	@Failure		403		{object}	map[string]interface{}
//	@Failure		409		{object}	map[string]interface{}
//	@Router			/reservations [post]
func (h *ReservationHandler) Create(c echo.Context) error

// My Reservations godoc
//
//	@Summary		Get My Reservations
//	@Description	Get all reservations of the logged-in user
//	@Tags			Reservations
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	map[string]interface{}
//	@Failure		401	{object}	map[string]interface{}
//	@Router			/reservations/me [get]
func (h *ReservationHandler) MyReservations(c echo.Context) error

// All Reservations godoc
//
//	@Summary		Get All Reservations
//	@Description	Get all reservations (Admin Only)
//	@Tags			Reservations
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	map[string]interface{}
//	@Failure		401	{object}	map[string]interface{}
//	@Failure		403	{object}	map[string]interface{}
//	@Router			/admin/reservations [get]
func (h *ReservationHandler) AllReservations(c echo.Context) error

// Cancel Reservation godoc
//
//	@Summary		Cancel Reservation
//	@Description	Cancel an existing reservation
//	@Tags			Reservations
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"Reservation ID"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		400	{object}	map[string]interface{}
//	@Failure		401	{object}	map[string]interface{}
//	@Failure		403	{object}	map[string]interface{}
//	@Failure		404	{object}	map[string]interface{}
//	@Router			/reservations/{id} [delete]
func (h *ReservationHandler) Cancel(c echo.Context) error

// Prevent unused import error during swagger generation.
var (
	_ dto.CreateReservationRequest
	_ dto.ReservationResponse
)
