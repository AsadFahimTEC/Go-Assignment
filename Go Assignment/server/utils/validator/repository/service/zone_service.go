package service

import (
	"errors"

	"spotsync/models"
	"spotsync/repository"
)

type ZoneResponse struct {
	ID             uint    `json:"id"`
	Name           string  `json:"name"`
	Type           string  `json:"type"`
	TotalCapacity  int     `json:"total_capacity"`
	AvailableSpots int     `json:"available_spots"`
	PricePerHour   float64 `json:"price_per_hour"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

type CreateZoneRequest struct {
	Name          string  `json:"name"`
	Type          string  `json:"type"`
	TotalCapacity int     `json:"total_capacity"`
	PricePerHour  float64 `json:"price_per_hour"`
}

type UpdateZoneRequest struct {
	Name          string  `json:"name"`
	Type          string  `json:"type"`
	TotalCapacity int     `json:"total_capacity"`
	PricePerHour  float64 `json:"price_per_hour"`
}

type ZoneService struct {
	Repo *repository.ZoneRepository
}

func NewZoneService(repo *repository.ZoneRepository) *ZoneService {
	return &ZoneService{
		Repo: repo,
	}
}

// Create Parking Zone
func (s *ZoneService) Create(req CreateZoneRequest) error {

	if req.Name == "" {
		return errors.New("zone name is required")
	}

	if req.TotalCapacity <= 0 {
		return errors.New("capacity must be greater than zero")
	}

	if req.PricePerHour <= 0 {
		return errors.New("price must be greater than zero")
	}

	zone := models.ParkingZone{
		Name:          req.Name,
		Type:          req.Type,
		TotalCapacity: req.TotalCapacity,
		PricePerHour:  req.PricePerHour,
	}

	return s.Repo.Create(&zone)
}

// Get All Parking Zones
func (s *ZoneService) GetAll() ([]ZoneResponse, error) {

	zones, err := s.Repo.GetAll()

	if err != nil {
		return nil, err
	}

	response := make([]ZoneResponse, 0)

	for _, zone := range zones {

		activeReservations, err := s.Repo.ActiveReservationCount(zone.ID)

		if err != nil {
			return nil, err
		}

		available := zone.TotalCapacity - int(activeReservations)

		if available < 0 {
			available = 0
		}

		response = append(response, ZoneResponse{
			ID:             zone.ID,
			Name:           zone.Name,
			Type:           zone.Type,
			TotalCapacity:  zone.TotalCapacity,
			AvailableSpots: available,
			PricePerHour:   zone.PricePerHour,
			CreatedAt:      zone.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:      zone.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return response, nil
}

// Get Zone By ID
func (s *ZoneService) GetByID(id uint) (*ZoneResponse, error) {

	zone, err := s.Repo.GetByID(id)

	if err != nil {
		return nil, err
	}

	activeReservations, err := s.Repo.ActiveReservationCount(zone.ID)

	if err != nil {
		return nil, err
	}

	available := zone.TotalCapacity - int(activeReservations)

	if available < 0 {
		available = 0
	}

	return &ZoneResponse{
		ID:             zone.ID,
		Name:           zone.Name,
		Type:           zone.Type,
		TotalCapacity:  zone.TotalCapacity,
		AvailableSpots: available,
		PricePerHour:   zone.PricePerHour,
		CreatedAt:      zone.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:      zone.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// Update Zone
func (s *ZoneService) Update(id uint, req UpdateZoneRequest) error {

	zone, err := s.Repo.GetByID(id)

	if err != nil {
		return err
	}

	if req.Name != "" {
		zone.Name = req.Name
	}

	if req.Type != "" {
		zone.Type = req.Type
	}

	if req.TotalCapacity > 0 {
		zone.TotalCapacity = req.TotalCapacity
	}

	if req.PricePerHour > 0 {
		zone.PricePerHour = req.PricePerHour
	}

	return s.Repo.Update(zone)
}

// Delete Zone
func (s *ZoneService) Delete(id uint) error {

	exists, err := s.Repo.Exists(id)

	if err != nil {
		return err
	}

	if !exists {
		return errors.New("parking zone not found")
	}

	return s.Repo.Delete(id)
}
