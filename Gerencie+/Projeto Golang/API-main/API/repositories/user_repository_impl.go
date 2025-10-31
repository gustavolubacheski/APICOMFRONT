package repositories

import (
	"database/sql"

	"github.com/gustavolubacheski/API/tree/main/API/models"
)

type userRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepositoryImpl{db: db}
}

func (r *userRepositoryImpl) GetAllUsers() ([]models.User, error) {
	rows, err := r.db.Query("SELECT * FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.Id, &user.Nome, &user.Email, &user.CPF_CNPJ, &user.Password, &user.ContaBancaria.Agencia, &user.ContaBancaria.Conta, &user.ContaBancaria.Banco, &user.ContaBancaria.Pix, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *userRepositoryImpl) GetUser(cpfCnpj string) (*models.User, error) {
	row := r.db.QueryRow("SELECT * FROM users WHERE cpf_cnpj = ?", cpfCnpj)
	var user models.User
	if err := row.Scan(&user.Id, &user.Nome, &user.Email, &user.CPF_CNPJ, &user.Password, &user.ContaBancaria.Agencia, &user.ContaBancaria.Conta, &user.ContaBancaria.Banco, &user.ContaBancaria.Pix, &user.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepositoryImpl) CreateUser(user models.User) error {
	_, err := r.db.Exec("INSERT INTO users (nome, email, cpf_cnpj, password, agencia, conta, banco, pix) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		user.Nome, user.Email, user.CPF_CNPJ, user.Password, user.ContaBancaria.Agencia, user.ContaBancaria.Conta, user.ContaBancaria.Banco, user.ContaBancaria.Pix)
	return err
}

func (r *userRepositoryImpl) UpdateUser(cpfCnpj string, user models.User) error {
	_, err := r.db.Exec("UPDATE users SET nome = ?, email = ?, agencia = ?, conta = ?, banco = ?, pix = ? WHERE cpf_cnpj = ?",
		user.Nome, user.Email, user.ContaBancaria.Agencia, user.ContaBancaria.Conta, user.ContaBancaria.Banco, user.ContaBancaria.Pix, cpfCnpj)
	return err
}

func (r *userRepositoryImpl) DeleteUser(cpfCnpj string) error {
	_, err := r.db.Exec("DELETE FROM users WHERE cpf_cnpj = ?", cpfCnpj)
	return err
}

func (r *userRepositoryImpl) UpdatePassword(cpfCnpj string, newPassword string) error {
	_, err := r.db.Exec("UPDATE users SET password = ? WHERE cpf_cnpj = ?", newPassword, cpfCnpj)
	return err
}
