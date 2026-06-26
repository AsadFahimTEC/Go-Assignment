package repository

import (
	"spotsync/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

// Create User
func (r *UserRepository) Create(user *models.User) error {
	return r.DB.Create(user).Error
}

// Get User By ID
func (r *UserRepository) GetByID(id uint) (*models.User, error) {

	var user models.User

	err := r.DB.
		First(&user, id).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Get User By Email
func (r *UserRepository) GetByEmail(email string) (*models.User, error) {

	var user models.User

	err := r.DB.
		Where("email = ?", email).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Get All Users
func (r *UserRepository) GetAll() ([]models.User, error) {

	var users []models.User

	err := r.DB.
		Order("id DESC").
		Find(&users).Error

	if err != nil {
		return nil, err
	}

	return users, nil
}

// Update User
func (r *UserRepository) Update(user *models.User) error {

	return r.DB.
		Save(user).Error
}

// Delete User
func (r *UserRepository) Delete(id uint) error {

	return r.DB.
		Delete(&models.User{}, id).Error
}

// Check User Exists
func (r *UserRepository) Exists(id uint) (bool, error) {

	var count int64

	err := r.DB.
		Model(&models.User{}).
		Where("id = ?", id).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// Get User With Reservations
func (r *UserRepository) GetWithReservations(id uint) (*models.User, error) {

	var user models.User

	err := r.DB.
		Preload("Reservations").
		Preload("Reservations.Zone").
		First(&user, id).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Get User By Email With Reservations
func (r *UserRepository) GetByEmailWithReservations(email string) (*models.User, error) {

	var user models.User

	err := r.DB.
		Preload("Reservations").
		Preload("Reservations.Zone").
		Where("email = ?", email).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}
func (r *UserRepository) GetAllPaginated(
	offset int,
	limit int,
) ([]models.User, int64, error) {

	var users []models.User
	var total int64

	if err := r.DB.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.DB.
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error

	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
