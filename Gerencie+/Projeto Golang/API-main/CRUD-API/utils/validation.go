package utils

import (
	"regexp"
)

var (
	cpfCnpjRegex = regexp.MustCompile(`^\d{3}\.\d{3}\.\d{3}-\d{2}$|^\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}$`)
)

func IsValidCPF(cpf string) bool {
	return cpfCnpjRegex.MatchString(cpf)
}

func IsValidCNPJ(cnpj string) bool {
	return cpfCnpjRegex.MatchString(cnpj)
}

func IsValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func IsValidBankAccount(agencia, conta, banco string) bool {
	agenciaRegex := regexp.MustCompile(`^\d{4}$`)
	contaRegex := regexp.MustCompile(`^\d{11}$`)
	bancoRegex := regexp.MustCompile(`^\d{3}$`)
	return agenciaRegex.MatchString(agencia) && contaRegex.MatchString(conta) && bancoRegex.MatchString(banco)
}

func IsValidAccountWithDV(agencia, conta, dv, banco string) bool {
	agenciaRegex := regexp.MustCompile(`^\d{4}$`)
	contaRegex := regexp.MustCompile(`^\d{11}$`)
	dvRegex := regexp.MustCompile(`^\d{1}$`)
	bancoRegex := regexp.MustCompile(`^\d{3}$`)
	return agenciaRegex.MatchString(agencia) && contaRegex.MatchString(conta) && dvRegex.MatchString(dv) && bancoRegex.MatchString(banco)
}

func IsValidPix(pix string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	phoneRegex := regexp.MustCompile(`^\+?[1-9]\d{1,14}$`)
	cpfCnpjRegex := regexp.MustCompile(`^\d{3}\.\d{3}\.\d{3}-\d{2}$|^\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}$`)
	return emailRegex.MatchString(pix) || phoneRegex.MatchString(pix) || cpfCnpjRegex.MatchString(pix)
}

func AllValidationsPass(cpfCnpj, email, agencia, conta, banco, pix string) bool {
	return IsValidCPF(cpfCnpj) || IsValidCNPJ(cpfCnpj) && IsValidEmail(email) && IsValidBankAccount(agencia, conta, banco) && IsValidPix(pix)
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func DetailedValidation(cpfCnpj, email, agencia, conta, banco, pix string) []ValidationError {
	var errors []ValidationError

	if !IsValidCPF(cpfCnpj) && !IsValidCNPJ(cpfCnpj) {
		if len(cpfCnpj) == 0 {
			errors = append(errors, ValidationError{
				Field:   "cpf_cnpj",
				Message: "CPF/CNPJ é obrigatório",
			})
		} else {
			errors = append(errors, ValidationError{
				Field:   "cpf_cnpj",
				Message: "CPF/CNPJ deve estar no formato 000.000.000-00 ou 00.000.000/0000-00",
			})
		}
	}

	if !IsValidEmail(email) {
		if len(email) == 0 {
			errors = append(errors, ValidationError{
				Field:   "email",
				Message: "E-mail é obrigatório",
			})
		} else {
			errors = append(errors, ValidationError{
				Field:   "email",
				Message: "E-mail deve ter um formato válido",
			})
		}
	}

	agenciaRegex := regexp.MustCompile(`^\d{4}$`)
	if !agenciaRegex.MatchString(agencia) {
		if len(agencia) == 0 {
			errors = append(errors, ValidationError{
				Field:   "agencia",
				Message: "Agência é obrigatória",
			})
		} else {
			errors = append(errors, ValidationError{
				Field:   "agencia",
				Message: "Agência deve ter exatamente 4 dígitos",
			})
		}
	}

	contaRegex := regexp.MustCompile(`^\d{11}$`)
	if !contaRegex.MatchString(conta) {
		if len(conta) == 0 {
			errors = append(errors, ValidationError{
				Field:   "conta",
				Message: "Conta é obrigatória",
			})
		} else {
			errors = append(errors, ValidationError{
				Field:   "conta",
				Message: "Conta deve ter exatamente 11 dígitos",
			})
		}
	}

	bancoRegex := regexp.MustCompile(`^\d{3}$`)
	if !bancoRegex.MatchString(banco) {
		if len(banco) == 0 {
			errors = append(errors, ValidationError{
				Field:   "banco",
				Message: "Banco é obrigatório",
			})
		} else {
			errors = append(errors, ValidationError{
				Field:   "banco",
				Message: "Código do banco deve ter exatamente 3 dígitos",
			})
		}
	}

	if !IsValidPix(pix) {
		if len(pix) == 0 {
			errors = append(errors, ValidationError{
				Field:   "pix",
				Message: "Chave PIX é obrigatória",
			})
		} else {
			errors = append(errors, ValidationError{
				Field:   "pix",
				Message: "Chave PIX deve ser um e-mail, telefone ou CPF/CNPJ válido",
			})
		}
	}

	return errors
}
