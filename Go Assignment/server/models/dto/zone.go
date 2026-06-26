package dto

import "time"

type CreateZoneRequest struct {
	Name string `json:"name" validate:"required,min=3,max=100"`

	Type string `json:"type" validate:"required,oneof=regular vip ev_charging accessible"`

	TotalCapacity int `json:"total_capacity" validate:"required,min=1"`

	PricePerHour float64 `json:"price_per_hour" validate:"required,gt=0"`
}

type UpdateZoneRequest struct {
	Name string `json:"name,omitempty"`

	Type string `json:"type,omitempty"`

	TotalCapacity int `json:"total_capacity,omitempty"`

	PricePerHour float64 `json:"price_per_hour,omitempty"`
}

type ZoneResponse struct {
	ID uint `json:"id"`

	Name string `json:"name"`

	Type string `json:"type"`

	TotalCapacity int `json:"total_capacity"`

	AvailableSpots int `json:"available_spots"`

	PricePerHour float64 `json:"price_per_hour"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`
}
