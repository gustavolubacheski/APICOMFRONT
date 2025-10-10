package repositories

import (
	"database/sql"

	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/models"
)

const (
	selectAllUsersQuery = "SELECT * FROM users"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetAllUsers() ([]models.User, error) {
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
