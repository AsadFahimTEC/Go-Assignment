package dto

import (
	"time"
)

type CreateReservationRequest struct {
	ZoneID uint `json:"zone_id" validate:"required"`

	LicensePlate string `json:"license_plate" validate:"required,min=3,max=20"`

	StartTime time.Time `json:"start_time" validate:"required"`

	EndTime time.Time `json:"end_time" validate:"required"`
}

type UpdateReservationRequest struct {
	Status string `json:"status" validate:"required,oneof=active cancelled completed"`
}

type ReservationResponse struct {
	ID uint `json:"id"`

	UserID uint `json:"user_id"`

	ZoneID uint `json:"zone_id"`

	UserName string `json:"user_name"`

	ZoneName string `json:"zone_name"`

	LicensePlate string `json:"license_plate"`

	Status string `json:"status"`

	StartTime time.Time `json:"start_time"`

	EndTime time.Time `json:"end_time"`

	CreatedAt time.Time `json:"created_at"`
}
