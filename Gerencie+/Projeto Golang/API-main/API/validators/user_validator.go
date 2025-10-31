package validators

import (
	"regexp"

	"github.com/go-playground/validator/v10"
	"github.com/gustavolubacheski/API/tree/main/API/models"
)

func ValidateUser(user models.User) error {
	validate := validator.New()
	validate.RegisterValidation("cpf_cnpj", validateCPFCNPJ)
	return validate.Struct(user)
}

func validateCPFCNPJ(fl validator.FieldLevel) bool {
	cpfCnpjRegex := `^\d{3}\.\d{3}\.\d{3}-\d{2}$|^\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}$`
	matched, _ := regexp.MatchString(cpfCnpjRegex, fl.Field().String())
	return matched
}
