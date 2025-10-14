package services

import (
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/models"
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/repositories"
)

type UserService interface {
	GetAllUsers() ([]models.User, error)
	GetUser(cpfCnpj string) (*models.User, error)
	CreateUser(user models.User) error
	UpdateUser(cpfCnpj string, user models.User) error
	DeleteUser(cpfCnpj string) error
}

type userService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) *userService {
	return &userService{repo: repo}
}

func (s *userService) GetAllUsers() ([]models.User, error) {
	return s.repo.GetAllUsers()
}

func (s *userService) GetUser(cpfCnpj string) (*models.User, error) {
	if err := models.ValidateCPFCNPJ(cpfCnpj); err != nil {
		return nil, err
	}

	return s.repo.GetUser(cpfCnpj)
}

func (s *userService) CreateUser(user models.User) error {
	if err := models.Validate(user); err != nil {
		return err
	}

	return s.repo.CreateUser(user)
}

func (s *userService) UpdateUser(cpfCnpj string, user models.User) error {
	if err := models.ValidateCPFCNPJ(cpfCnpj); err != nil {
		return err
	}

	if err := models.Validate(user); err != nil {
		return err
	}

	return s.repo.UpdateUser(cpfCnpj, user)
}

func (s *userService) DeleteUser(cpfCnpj string) error {
	if err := models.ValidateCPFCNPJ(cpfCnpj); err != nil {
		return err
	}

	return s.repo.DeleteUser(cpfCnpj)
}
