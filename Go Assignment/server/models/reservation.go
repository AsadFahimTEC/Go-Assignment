package models

import (
	"time"

	"gorm.io/gorm"
)

type Reservation struct {
	gorm.Model

	UserID uint
	ZoneID uint

	LicensePlate string

	StartTime time.Time
	EndTime   time.Time

	Status string `gorm:"default:active"`

	User User        `gorm:"foreignKey:UserID"`
	Zone ParkingZone `gorm:"foreignKey:ZoneID"`
}
