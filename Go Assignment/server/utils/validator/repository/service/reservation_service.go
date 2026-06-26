package service

import (
	"errors"
	"time"

	"spotsync/models"
	"spotsync/repository"

	"gorm.io/gorm"
)

type CreateReservationRequest struct {
	ZoneID       uint      `json:"zone_id"`
	LicensePlate string    `json:"license_plate"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
}

type ReservationResponse struct {
	ID           uint      `json:"id"`
	UserID       uint      `json:"user_id"`
	ZoneID       uint      `json:"zone_id"`
	LicensePlate string    `json:"license_plate"`
	Status       string    `json:"status"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
}

type ReservationService struct {
	DB   *gorm.DB
	Repo *repository.ReservationRepository
}

func NewReservationService(
	db *gorm.DB,
	repo *repository.ReservationRepository,
) *ReservationService {

	return &ReservationService{
		DB:   db,
		Repo: repo,
	}
}

// Create Reservation (Transaction + FOR UPDATE)
func (s *ReservationService) Create(
	userID uint,
	req CreateReservationRequest,
) error {

	if req.ZoneID == 0 {
		return errors.New("zone id is required")
	}

	if req.LicensePlate == "" {
		return errors.New("license plate is required")
	}

	if req.StartTime.After(req.EndTime) {
		return errors.New("invalid reservation time")
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {

		// Lock zone row
		zone, err := s.Repo.LockZone(tx, req.ZoneID)

		if err != nil {
			return err
		}

		// Count active reservations
		count, err := s.Repo.ActiveReservationCount(tx, req.ZoneID)

		if err != nil {
			return err
		}

		// Capacity check
		if int(count) >= zone.TotalCapacity {
			return errors.New("parking zone is full")
		}

		reservation := models.Reservation{
			UserID:       userID,
			ZoneID:       req.ZoneID,
			LicensePlate: req.LicensePlate,
			Status:       "active",
		}

		return s.Repo.Create(tx, &reservation)
	})
}

// Driver Reservations
func (s *ReservationService) MyReservations(userID uint) ([]models.Reservation, error) {
	return s.Repo.GetUserReservations(userID)
}

// Admin Reservations
func (s *ReservationService) AllReservations() ([]models.Reservation, error) {
	return s.Repo.GetAllReservations()
}

// Cancel Reservation
func (s *ReservationService) Cancel(id uint) error {

	_, err := s.Repo.FindByID(id)

	if err != nil {
		return err
	}

	return s.Repo.Delete(id)
}
