package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/models"
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/services"
)

type UserController interface {
	ShowUsers() ([]models.User, error)
}

type UserHandler struct {
	service *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) ShowUsers() ([]models.User, error) {
	var users []models.User
	users, err := h.service.GetAllUsers()
	if err != nil {
		return nil, err
	}

	return users, nil
}

// GetUsers is an HTTP handler for the GET /users endpoint
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.ShowUsers()
	if err != nil {
		http.Error(w, "Failed to retrieve users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
