package handlers

import (
	"net/http"

	"spotsync/dto"
	"spotsync/service"
	"spotsync/utils"
	"spotsync/validator"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	Service *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {

	return &AuthHandler{
		Service: service,
	}
}

func (h *AuthHandler) Register(c echo.Context) error {

	var req dto.RegisterRequest

	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid request", err.Error())
	}

	if err := validator.Validate.Struct(req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	if err := h.Service.Register(req); err != nil {
		return utils.Error(c, http.StatusBadRequest, err.Error(), nil)
	}

	return utils.Success(
		c,
		http.StatusCreated,
		"User registered successfully",
		nil,
	)
}

func (h *AuthHandler) Login(c echo.Context) error {

	var req dto.LoginRequest

	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid request", err.Error())
	}

	if err := validator.Validate.Struct(req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	res, err := h.Service.Login(req)

	if err != nil {
		return utils.Error(c, http.StatusUnauthorized, err.Error(), nil)
	}

	return utils.Success(
		c,
		http.StatusOK,
		"Login successful",
		res,
	)
}
