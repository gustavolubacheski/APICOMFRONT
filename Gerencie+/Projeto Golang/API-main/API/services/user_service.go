package services

import (
	"github.com/gustavolubacheski/API/tree/main/API/models"
	"github.com/gustavolubacheski/API/tree/main/API/repositories"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	GetAllUsers() ([]models.User, error)
	GetUser(cpfCnpj string) (*models.User, error)
	CreateUser(user models.User) error
	UpdateUser(cpfCnpj string, user models.User) error
	DeleteUser(cpfCnpj string) error
	UpdatePassword(cpfCnpj string, newPassword string) error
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
	return s.repo.GetUser(cpfCnpj)
}

func (s *userService) CreateUser(user models.User) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)
	return s.repo.CreateUser(user)
}

func (s *userService) UpdateUser(cpfCnpj string, user models.User) error {
	return s.repo.UpdateUser(cpfCnpj, user)
}

func (s *userService) DeleteUser(cpfCnpj string) error {
	return s.repo.DeleteUser(cpfCnpj)
}

func (s *userService) UpdatePassword(cpfCnpj string, newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.UpdatePassword(cpfCnpj, string(hashedPassword))
}
