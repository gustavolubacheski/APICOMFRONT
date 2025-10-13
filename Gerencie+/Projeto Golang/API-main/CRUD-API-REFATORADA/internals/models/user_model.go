package models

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
