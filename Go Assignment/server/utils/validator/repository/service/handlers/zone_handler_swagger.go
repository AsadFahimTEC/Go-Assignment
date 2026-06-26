package handlers

import (
	"spotsync/dto"

	"github.com/labstack/echo/v4"
)

// Create godoc
//
//	@Summary		Create Parking Zone
//	@Description	Create a new parking zone (Admin Only)
//	@Tags			Parking Zones
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		dto.CreateZoneRequest	true	"Create Zone"
//	@Success		201		{object}	map[string]interface{}
//	@Failure		400		{object}	map[string]interface{}
//	@Failure		401		{object}	map[string]interface{}
//	@Failure		403		{object}	map[string]interface{}
//	@Router			/zones [post]
func (h *ZoneHandler) Create(c echo.Context) error

// GetAll godoc
//
//	@Summary		Get All Parking Zones
//	@Description	Get all parking zones
//	@Tags			Parking Zones
//	@Produce		json
//	@Success		200		{object}	map[string]interface{}
//	@Router			/zones [get]
func (h *ZoneHandler) GetAll(c echo.Context) error

// GetByID godoc
//
//	@Summary		Get Parking Zone By ID
//	@Description	Get a parking zone by its ID
//	@Tags			Parking Zones
//	@Produce		json
//	@Param			id	path		int	true	"Zone ID"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		404	{object}	map[string]interface{}
//	@Router			/zones/{id} [get]
func (h *ZoneHandler) GetByID(c echo.Context) error

// Update godoc
//
//	@Summary		Update Parking Zone
//	@Description	Update a parking zone (Admin Only)
//	@Tags			Parking Zones
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int						true	"Zone ID"
//	@Param			request	body		dto.UpdateZoneRequest	true	"Update Zone"
//	@Success		200		{object}	map[string]interface{}
//	@Failure		400		{object}	map[string]interface{}
//	@Failure		401		{object}	map[string]interface{}
//	@Failure		403		{object}	map[string]interface{}
//	@Failure		404		{object}	map[string]interface{}
//	@Router			/zones/{id} [put]
func (h *ZoneHandler) Update(c echo.Context) error

// Delete godoc
//
//	@Summary		Delete Parking Zone
//	@Description	Delete a parking zone (Admin Only)
//	@Tags			Parking Zones
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"Zone ID"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		400	{object}	map[string]interface{}
//	@Failure		401	{object}	map[string]interface{}
//	@Failure		403	{object}	map[string]interface{}
//	@Failure		404	{object}	map[string]interface{}
//	@Router			/zones/{id} [delete]
func (h *ZoneHandler) Delete(c echo.Context) error

// Prevent unused import error during swagger generation.
var (
	_ dto.CreateZoneRequest
	_ dto.UpdateZoneRequest
)
