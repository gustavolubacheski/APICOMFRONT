package models

type User struct {
	Id            int           `json:"id"`
	Nome          string        `json:"name" validate:"required"`
	Email         string        `json:"email" validate:"required,email"`
	CPF_CNPJ      string        `json:"cpf_cnpj" validate:"required,cpf_cnpj"`
	Password      string        `json:"password" validate:"required,min=8"`
	ContaBancaria ContaBancaria `json:"conta_bancaria" validate:"required"`
	CreatedAt     string        `json:"created_at"`
}

type ContaBancaria struct {
	Agencia string `json:"agencia" validate:"required,min=3"`
	Conta   string `json:"conta" validate:"required,min=4"`
	Banco   string `json:"banco" validate:"required"`
	Pix     string `json:"pix" validate:"omitempty,pix"`
}
