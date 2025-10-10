package models

type User struct {
	Id            int
	Nome          string
	Email         string
	CPF_CNPJ      string
	ContaBancaria ContaBancaria
	CreatedAt     string
}

type ContaBancaria struct {
	Agencia string
	Conta   string
	Banco   string
	Pix     string
}
