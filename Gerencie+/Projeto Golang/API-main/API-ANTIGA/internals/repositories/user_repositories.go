package repositories

import (
	"database/sql"

	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/models"
)

const (
	selectAllUsersQuery = "SELECT * FROM users"
	selectUserQuery     = "SELECT * FROM users WHERE cpf_cnpj = ?"
	updateUserQuery     = "UPDATE users SET nome = ?, email = ?, agencia = ?, conta = ?, banco = ?, pix = ? WHERE cpf_cnpj = ?"
	deleteUserQuery     = "DELETE FROM users WHERE cpf_cnpj = ?"
	createUserQuery     = "INSERT INTO users (nome, email, cpf_cnpj, agencia, conta, banco, pix) VALUES (?, ?, ?, ?, ?, ?, ?)"
)

type UserRepository interface {
	CreateUser(user models.User) error
	GetAllUsers() ([]models.User, error)
	GetUser(cpfCnpj string) (*models.User, error)
	UpdateUser(cpfCnpj string, user models.User) error
	DeleteUser(cpfCnpj string) error
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateUser(user models.User) error {
	_, err := r.db.Exec(createUserQuery, user.Nome, user.Email, user.CPF_CNPJ, user.ContaBancaria.Agencia, user.ContaBancaria.Conta, user.ContaBancaria.Banco, user.ContaBancaria.Pix)
	return err
}

func (r *userRepository) GetAllUsers() ([]models.User, error) {
	rows, err := r.db.Query(selectAllUsersQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.Id, &user.Nome, &user.Email, &user.CPF_CNPJ, &user.ContaBancaria.Agencia, &user.ContaBancaria.Conta, &user.ContaBancaria.Banco, &user.ContaBancaria.Pix, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func (r *userRepository) GetUser(cpfCnpj string) (*models.User, error) {
	row := r.db.QueryRow(selectUserQuery, cpfCnpj)
	var user models.User
	if err := row.Scan(&user.Id, &user.Nome, &user.Email, &user.CPF_CNPJ, &user.ContaBancaria.Agencia, &user.ContaBancaria.Conta, &user.ContaBancaria.Banco, &user.ContaBancaria.Pix, &user.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) UpdateUser(cpfCnpj string, user models.User) error {
	_, err := r.db.Exec(updateUserQuery, user.Nome, user.Email, user.ContaBancaria.Agencia, user.ContaBancaria.Conta, user.ContaBancaria.Banco, user.ContaBancaria.Pix, cpfCnpj)
	return err
}

func (r *userRepository) DeleteUser(cpfCnpj string) error {
	_, err := r.db.Exec(deleteUserQuery, cpfCnpj)
	return err
}
