package models

import "gorm.io/gorm"

type ParkingZone struct {
	gorm.Model

	Name          string  `gorm:"not null"`
	Type          string  `gorm:"not null"`
	TotalCapacity int     `gorm:"not null"`
	PricePerHour  float64 `gorm:"not null"`

	Reservations []Reservation
}
