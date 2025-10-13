package controllers

import (
	"encoding/json"
	"log"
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

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.GetAllUsers()
	if err != nil {
		// Log the actual error for debugging
		log.Printf("Error retrieving users: %v", err)
		http.Error(w, "Failed to retrieve users: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	// Get CPF/CNPJ from URL path parameter
	cpfCnpj := r.PathValue("cpf_cnpj")

	if cpfCnpj == "" {
		// Fallback to query parameter for backwards compatibility
		cpfCnpjs, exists := r.URL.Query()["cpf_cnpj"]
		if !exists || len(cpfCnpjs) == 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Missing 'cpf_cnpj' parameter"})
			return
		}
		cpfCnpj = cpfCnpjs[0]
	}

	user, err := h.service.GetUser(cpfCnpj)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to retrieve user: " + err.Error()})
		return
	}

	if user == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "User not found"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request payload"})
		return
	}

	if err := h.service.CreateUser(user); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to create user: " + err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User created successfully"})
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	// Get CPF/CNPJ from URL path parameter
	cpfCnpj := r.PathValue("cpf_cnpj")

	if cpfCnpj == "" {
		// Fallback to query parameter for backwards compatibility
		cpfCnpjs, exists := r.URL.Query()["cpf_cnpj"]
		if !exists || len(cpfCnpjs) == 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Missing 'cpf_cnpj' parameter"})
			return
		}
		cpfCnpj = cpfCnpjs[0]
	}

	var user models.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request payload"})
		return
	}

	if err := h.service.UpdateUser(cpfCnpj, user); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to update user: " + err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "User updated successfully"})
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	// Get CPF/CNPJ from URL path parameter
	cpfCnpj := r.PathValue("cpf_cnpj")

	if cpfCnpj == "" {
		// Fallback to query parameter for backwards compatibility
		cpfCnpjs, exists := r.URL.Query()["cpf_cnpj"]
		if !exists || len(cpfCnpjs) == 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Missing 'cpf_cnpj' parameter"})
			return
		}
		cpfCnpj = cpfCnpjs[0]
	}

	if err := h.service.DeleteUser(cpfCnpj); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to delete user: " + err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "User deleted successfully"})
}
