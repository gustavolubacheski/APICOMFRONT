package services

import (
	"errors"
	"regexp"
	"strings"

	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/models"
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/repositories"
)

type UserService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetAllUsers() ([]models.User, error) {
	return s.repo.GetAllUsers()
}

func (s *UserService) GetUser(cpfCnpj string) (*models.User, error) {
	// Validate CPF/CNPJ
	if err := s.validateCPFCNPJ(cpfCnpj); err != nil {
		return nil, err
	}

	return s.repo.GetUser(cpfCnpj)
}

func (s *UserService) CreateUser(user models.User) error {
	// Validate user fields
	if err := s.validateUser(user); err != nil {
		return err
	}

	return s.repo.CreateUser(user)
}

func (s *UserService) validateUser(user models.User) error {
	if strings.TrimSpace(user.Nome) == "" {
		return errors.New("nome is required")
	}
	if len(user.Nome) < 2 {
		return errors.New("nome must be at least 2 characters long")
	}

	if strings.TrimSpace(user.Email) == "" {
		return errors.New("email is required")
	}
	emailRegex := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	if matched, _ := regexp.MatchString(emailRegex, user.Email); !matched {
		return errors.New("invalid email format")
	}

	if strings.TrimSpace(user.CPF_CNPJ) == "" {
		return errors.New("CPF/CNPJ is required")
	}
	cpfCnpj := regexp.MustCompile(`[^0-9]`).ReplaceAllString(user.CPF_CNPJ, "")
	if len(cpfCnpj) != 11 && len(cpfCnpj) != 14 {
		return errors.New("CPF must have 11 digits or CNPJ must have 14 digits")
	}

	if err := s.validateContaBancaria(user.ContaBancaria); err != nil {
		return err
	}

	return nil
}

func (s *UserService) validateContaBancaria(conta models.ContaBancaria) error {
	if strings.TrimSpace(conta.Banco) == "" {
		return errors.New("banco is required")
	}

	if strings.TrimSpace(conta.Agencia) == "" {
		return errors.New("agencia is required")
	}
	if len(conta.Agencia) < 3 {
		return errors.New("agencia must be at least 3 characters long")
	}

	if strings.TrimSpace(conta.Conta) == "" {
		return errors.New("conta is required")
	}
	if len(conta.Conta) < 4 {
		return errors.New("conta must be at least 4 characters long")
	}

	if strings.TrimSpace(conta.Pix) != "" {
		pixRegex := `^[a-zA-Z0-9._%+-@-]+$`
		if matched, _ := regexp.MatchString(pixRegex, conta.Pix); !matched {
			return errors.New("invalid PIX format")
		}
	}

	return nil
}

func (s *UserService) validateCPFCNPJ(cpfCnpj string) error {
	if strings.TrimSpace(cpfCnpj) == "" {
		return errors.New("CPF/CNPJ is required")
	}

	cleanCpfCnpj := regexp.MustCompile(`[^0-9]`).ReplaceAllString(cpfCnpj, "")
	if len(cleanCpfCnpj) != 11 && len(cleanCpfCnpj) != 14 {
		return errors.New("CPF must have 11 digits or CNPJ must have 14 digits")
	}

	return nil
}

func (s *UserService) UpdateUser(cpfCnpj string, user models.User) error {
	if err := s.validateCPFCNPJ(cpfCnpj); err != nil {
		return err
	}

	// Validate user fields
	if err := s.validateUser(user); err != nil {
		return err
	}

	return s.repo.UpdateUser(cpfCnpj, user)
}

func (s *UserService) DeleteUser(cpfCnpj string) error {
	if err := s.validateCPFCNPJ(cpfCnpj); err != nil {
		return err
	}

	return s.repo.DeleteUser(cpfCnpj)
}
