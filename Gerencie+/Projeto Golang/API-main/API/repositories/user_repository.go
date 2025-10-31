package repositories

import "github.com/gustavolubacheski/API/tree/main/API/models"

type UserRepository interface {
	GetAllUsers() ([]models.User, error)
	GetUser(cpfCnpj string) (*models.User, error)
	CreateUser(user models.User) error
	UpdateUser(cpfCnpj string, user models.User) error
	DeleteUser(cpfCnpj string) error
	UpdatePassword(cpfCnpj string, newPassword string) error
}
