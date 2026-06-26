package service

import (
	"errors"

	"spotsync/dto"
	"spotsync/models"
	"spotsync/repository"
	"spotsync/utils"
)

type AuthService struct {
	Repo *repository.AuthRepository
}

func NewAuthService(repo *repository.AuthRepository) *AuthService {

	return &AuthService{
		Repo: repo,
	}
}

func (s *AuthService) Register(req dto.RegisterRequest) error {

	_, err := s.Repo.FindByEmail(req.Email)

	if err == nil {

		return errors.New("email already exists")

	}

	hash, err := utils.HashPassword(req.Password)

	if err != nil {

		return err

	}

	role := req.Role

	if role == "" {

		role = "driver"

	}

	user := models.User{

		Name: req.Name,

		Email: req.Email,

		Password: hash,

		Role: role,
	}

	return s.Repo.Create(&user)
}
