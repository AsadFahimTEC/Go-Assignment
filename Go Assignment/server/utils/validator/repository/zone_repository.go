package repository

import (
	"spotsync/models"

	"gorm.io/gorm"
)

type ZoneRepository struct {
	DB *gorm.DB
}

func NewZoneRepository(db *gorm.DB) *ZoneRepository {
	return &ZoneRepository{
		DB: db,
	}
}

// Create Parking Zone
func (r *ZoneRepository) Create(zone *models.ParkingZone) error {
	return r.DB.Create(zone).Error
}

// Get All Parking Zones
func (r *ZoneRepository) GetAll() ([]models.ParkingZone, error) {

	var zones []models.ParkingZone

	err := r.DB.
		Order("id desc").
		Find(&zones).Error

	if err != nil {
		return nil, err
	}

	return zones, nil
}

// Get Single Parking Zone
func (r *ZoneRepository) GetByID(id uint) (*models.ParkingZone, error) {

	var zone models.ParkingZone

	err := r.DB.
		First(&zone, id).Error

	if err != nil {
		return nil, err
	}

	return &zone, nil
}

// Update Parking Zone
func (r *ZoneRepository) Update(zone *models.ParkingZone) error {

	return r.DB.
		Save(zone).Error
}

// Delete Parking Zone
func (r *ZoneRepository) Delete(id uint) error {

	return r.DB.
		Delete(&models.ParkingZone{}, id).Error
}

// Count Active Reservations
func (r *ZoneRepository) ActiveReservationCount(zoneID uint) (int64, error) {

	var count int64

	err := r.DB.
		Model(&models.Reservation{}).
		Where("zone_id = ? AND status = ?", zoneID, "active").
		Count(&count).Error

	if err != nil {
		return 0, err
	}

	return count, nil
}

// Check Zone Exists
func (r *ZoneRepository) Exists(id uint) (bool, error) {

	var count int64

	err := r.DB.
		Model(&models.ParkingZone{}).
		Where("id = ?", id).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

package utils

import (
	"math"
	"strconv"

	"github.com/labstack/echo/v4"
)

type Pagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

func GetPagination(c echo.Context) (page int, limit int, offset int) {

	page = 1
	limit = 10

	if p := c.QueryParam("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}

	if l := c.QueryParam("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}

	offset = (page - 1) * limit

	return
}

func NewPagination(
	page int,
	limit int,
	total int64,
) Pagination {

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	if totalPages == 0 {
		totalPages = 1
	}

	return Pagination{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}