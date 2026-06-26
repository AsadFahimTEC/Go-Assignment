package handlers

import (
	"net/http"
	"strconv"

	"spotsync/service"
	"spotsync/utils"

	"github.com/labstack/echo/v4"
)

type ZoneHandler struct {
	Service *service.ZoneService
}

func NewZoneHandler(service *service.ZoneService) *ZoneHandler {
	return &ZoneHandler{
		Service: service,
	}
}

// POST /api/v1/zones
func (h *ZoneHandler) Create(c echo.Context) error {

	var req service.CreateZoneRequest

	if err := c.Bind(&req); err != nil {
		return utils.Error(
			c,
			http.StatusBadRequest,
			"Invalid request body",
			err.Error(),
		)
	}

	if err := h.Service.Create(req); err != nil {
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
		"Parking zone created successfully",
		nil,
	)
}

// GET /api/v1/zones
func (h *ZoneHandler) GetAll(c echo.Context) error {

	result, err := h.Service.GetAll()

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
		"Parking zones retrieved successfully",
		result,
	)
}

// GET /api/v1/zones/:id
func (h *ZoneHandler) GetByID(c echo.Context) error {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		return utils.Error(
			c,
			http.StatusBadRequest,
			"Invalid zone id",
			nil,
		)

	}

	result, err := h.Service.GetByID(uint(id))

	if err != nil {

		return utils.Error(
			c,
			http.StatusNotFound,
			err.Error(),
			nil,
		)

	}

	return utils.Success(
		c,
		http.StatusOK,
		"Parking zone retrieved successfully",
		result,
	)
}

// PUT /api/v1/zones/:id
func (h *ZoneHandler) Update(c echo.Context) error {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		return utils.Error(
			c,
			http.StatusBadRequest,
			"Invalid zone id",
			nil,
		)

	}

	var req service.UpdateZoneRequest

	if err := c.Bind(&req); err != nil {

		return utils.Error(
			c,
			http.StatusBadRequest,
			"Invalid request body",
			err.Error(),
		)

	}

	if err := h.Service.Update(uint(id), req); err != nil {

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
		"Parking zone updated successfully",
		nil,
	)
}

// DELETE /api/v1/zones/:id
func (h *ZoneHandler) Delete(c echo.Context) error {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		return utils.Error(
			c,
			http.StatusBadRequest,
			"Invalid zone id",
			nil,
		)

	}

	if err := h.Service.Delete(uint(id)); err != nil {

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
		"Parking zone deleted successfully",
		nil,
	)
}
