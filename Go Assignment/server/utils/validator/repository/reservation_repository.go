package repository

import (
	"spotsync/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ReservationRepository struct {
	DB *gorm.DB
}

func NewReservationRepository(db *gorm.DB) *ReservationRepository {
	return &ReservationRepository{
		DB: db,
	}
}

// Create Reservation
func (r *ReservationRepository) Create(tx *gorm.DB, reservation *models.Reservation) error {
	return tx.Create(reservation).Error
}

// Lock Parking Zone (FOR UPDATE)
func (r *ReservationRepository) LockZone(tx *gorm.DB, zoneID uint) (*models.ParkingZone, error) {

	var zone models.ParkingZone

	err := tx.
		Clauses(clause.Locking{
			Strength: "UPDATE",
		}).
		First(&zone, zoneID).Error

	if err != nil {
		return nil, err
	}

	return &zone, nil
}

// Active Reservation Count
func (r *ReservationRepository) ActiveReservationCount(
	tx *gorm.DB,
	zoneID uint,
) (int64, error) {

	var count int64

	err := tx.
		Model(&models.Reservation{}).
		Where("zone_id = ?", zoneID).
		Where("status = ?", "active").
		Count(&count).Error

	if err != nil {
		return 0, err
	}

	return count, nil
}

// Find Reservation By ID
func (r *ReservationRepository) FindByID(id uint) (*models.Reservation, error) {

	var reservation models.Reservation

	err := r.DB.
		Preload("User").
		Preload("Zone").
		First(&reservation, id).Error

	if err != nil {
		return nil, err
	}

	return &reservation, nil
}

// Driver Reservations
func (r *ReservationRepository) GetUserReservations(
	userID uint,
) ([]models.Reservation, error) {

	var reservations []models.Reservation

	err := r.DB.
		Preload("Zone").
		Where("user_id = ?", userID).
		Order("id desc").
		Find(&reservations).Error

	if err != nil {
		return nil, err
	}

	return reservations, nil
}

// Admin Reservations
func (r *ReservationRepository) GetAllReservations() ([]models.Reservation, error) {

	var reservations []models.Reservation

	err := r.DB.
		Preload("User").
		Preload("Zone").
		Order("id desc").
		Find(&reservations).Error

	if err != nil {
		return nil, err
	}

	return reservations, nil
}

// Cancel Reservation
func (r *ReservationRepository) Delete(id uint) error {

	return r.DB.
		Delete(&models.Reservation{}, id).Error
}

func (r *ReservationRepository) GetAllPaginated(
	offset int,
	limit int,
) ([]models.Reservation, int64, error) {

	var reservations []models.Reservation
	var total int64

	if err := r.DB.Model(&models.Reservation{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.DB.
		Preload("User").
		Preload("Zone").
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&reservations).Error

	if err != nil {
		return nil, 0, err
	}

	return reservations, total, nil
}
