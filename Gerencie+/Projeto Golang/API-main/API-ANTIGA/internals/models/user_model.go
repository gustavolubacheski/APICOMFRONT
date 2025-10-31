package models

import (
	"errors"
	"regexp"
	"strings"
)

type User struct {
	Id            int           `json:"id"`
	Nome          string        `json:"name"`
	Email         string        `json:"email"`
	CPF_CNPJ      string        `json:"cpf_cnpj"`
	ContaBancaria ContaBancaria `json:"conta_bancaria"`
	CreatedAt     string        `json:"created_at"`
}

type ContaBancaria struct {
	Agencia string `json:"agencia"`
	Conta   string `json:"conta"`
	Banco   string `json:"banco"`
	Pix     string `json:"pix"`
}

func Validate(user User) error {
	if strings.TrimSpace(user.Nome) == "" {
		return errors.New("nome is required")
	}

	if strings.TrimSpace(user.Email) == "" {
		return errors.New("email is required")
	}

	emailRegex := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	if matched, _ := regexp.MatchString(emailRegex, user.Email); !matched {
		return errors.New("invalid email format")
	}

	cpfCnpjRegex := `^\d{3}\.\d{3}\.\d{3}-\d{2}$|^\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}$`
	if matched, _ := regexp.MatchString(cpfCnpjRegex, user.CPF_CNPJ); !matched {
		return errors.New("invalid CPF/CNPJ format")
	}

	if err := ValidateConta(user.ContaBancaria); err != nil {
		return err
	}

	return nil
}

func ValidateConta(c ContaBancaria) error {
	if strings.TrimSpace(c.Banco) == "" {
		return errors.New("banco is required")
	}

	if strings.TrimSpace(c.Agencia) == "" {
		return errors.New("agencia is required")
	}

	if len(c.Agencia) < 3 {
		return errors.New("agencia must be at least 3 characters long")
	}
	if strings.TrimSpace(c.Conta) == "" {
		return errors.New("conta is required")
	}

	if len(c.Conta) < 4 {
		return errors.New("conta must be at least 4 characters long")
	}

	if strings.TrimSpace(c.Pix) != "" {
		pixRegex := `^[a-zA-Z0-9._%+-@-]+$`
		if matched, _ := regexp.MatchString(pixRegex, c.Pix); !matched {
			return errors.New("invalid PIX format")
		}
	}

	return nil
}

func ValidateCPFCNPJ(cpfCnpj string) error {
	cpfCnpjRegex := `^\d{3}\.\d{3}\.\d{3}-\d{2}$|^\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}$`
	if matched, _ := regexp.MatchString(cpfCnpjRegex, cpfCnpj); !matched {
		return errors.New("invalid CPF/CNPJ format")
	}

	return nil
}
