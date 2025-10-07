package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"github.com/gustavolubacheski/API/CRUD-API/models"
	"github.com/gustavolubacheski/API/CRUD-API/utils"
)

func NewRouter() *mux.Router {
	r := mux.NewRouter().StrictSlash(true)

	r.HandleFunc("/users", usersGetHandler).Methods("GET")
	r.HandleFunc("/users", usersPostHandler).Methods("POST")
	r.HandleFunc("/users/{cpf_cnpj}", usersGetByCPFHandler).Methods("GET")
	r.HandleFunc("/users/{cpf_cnpj}", usersDeleteByCPFHandler).Methods("DELETE")
	r.HandleFunc("/users/{cpf_cnpj}", usersUpdateByCPFHandler).Methods("PUT")
	r.HandleFunc("/banks", banksGetHandler).Methods("GET")
	return r
}

func ContentTypeJson(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}

func usersGetHandler(w http.ResponseWriter, r *http.Request) {
	ContentTypeJson(w)
	users, err := models.GetUsers()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(struct {
			Error  string `json:"error"`
			Status int    `json:"status"`
		}{
			Error:  "INTERNAL SERVER ERROR",
			Status: 500,
		})
		return
	}
	json.NewEncoder(w).Encode(users)
}

func usersPostHandler(w http.ResponseWriter, r *http.Request) {
	ContentTypeJson(w)
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(struct {
			Error  string `json:"error"`
			Status int    `json:"status"`
		}{
			Error:  "INVALID JSON",
			Status: 400,
		})
		return
	}
	_, err := models.NewUser(user)
	if err != nil {
		fmt.Println("Database Error:", err)

		if strings.HasPrefix(err.Error(), "validation_errors:") {
			errorStr := strings.TrimPrefix(err.Error(), "validation_errors:")
			var validationErrors []utils.ValidationError

			json.Unmarshal([]byte(errorStr), &validationErrors)

			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(struct {
				Error            string                  `json:"error"`
				Status           int                     `json:"status"`
				ValidationErrors []utils.ValidationError `json:"validation_errors"`
			}{
				Error:            "VALIDATION_FAILED",
				Status:           422,
				ValidationErrors: validationErrors,
			})
			return
		}

		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(struct {
			Error  string `json:"error"`
			Status int    `json:"status"`
		}{
			Error:  "UNPROCESSABLE ENTITY",
			Status: 422,
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(struct {
		Message string `json:"message"`
		Status  int    `json:"status"`
	}{
		Message: "Usuário criado com sucesso",
		Status:  201,
	})
}

func usersGetByCPFHandler(w http.ResponseWriter, r *http.Request) {
	ContentTypeJson(w)
	params := mux.Vars(r)
	cpf := params["cpf_cnpj"]
	user, err := models.GetUserByCPF(cpf)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(struct {
			Error  string `json:"error"`
			Status int    `json:"status"`
		}{
			Error:  "Usuário não encontrado",
			Status: http.StatusNotFound,
		})
		return
	}
	json.NewEncoder(w).Encode(user)
}

func usersDeleteByCPFHandler(w http.ResponseWriter, r *http.Request) {
	ContentTypeJson(w)
	params := mux.Vars(r)
	cpf := params["cpf_cnpj"]
	rowsAffected, err := models.DeleteUserByCPF(cpf)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(struct {
			Error  string `json:"error"`
			Status int    `json:"status"`
		}{
			Error:  "Erro ao deletar usuário",
			Status: http.StatusInternalServerError,
		})
		return
	}

	if rowsAffected == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(struct {
			Error  string `json:"error"`
			Status int    `json:"status"`
		}{Error: "User not found", Status: http.StatusNotFound})
		return
	}

	json.NewEncoder(w).Encode(struct {
		Message string `json:"message"`
		Status  int    `json:"status"`
	}{
		Message: "Usuário deletado com sucesso",
		Status:  200,
	})
}

func usersUpdateByCPFHandler(w http.ResponseWriter, r *http.Request) {
	ContentTypeJson(w)
	params := mux.Vars(r)
	cpf := params["cpf_cnpj"]

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(struct {
			Error  string `json:"error"`
			Status int    `json:"status"`
		}{Error: "INVALID JSON", Status: http.StatusBadRequest})
		return
	}

	user.CPF_CNPJ = cpf

	rowsAffected, err := models.UpdateUser(user)
	if err != nil {
		fmt.Println("Database Error:", err)

		if strings.HasPrefix(err.Error(), "validation_errors:") {
			errorStr := strings.TrimPrefix(err.Error(), "validation_errors:")
			var validationErrors []utils.ValidationError

			json.Unmarshal([]byte(errorStr), &validationErrors)

			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(struct {
				Error            string                  `json:"error"`
				Status           int                     `json:"status"`
				ValidationErrors []utils.ValidationError `json:"validation_errors"`
			}{
				Error:            "VALIDATION_FAILED",
				Status:           422,
				ValidationErrors: validationErrors,
			})
			return
		}

		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(struct {
			Error  string `json:"error"`
			Status int    `json:"status"`
		}{
			Error:  "UNPROCESSABLE ENTITY",
			Status: 422,
		})
		return
	}

	if rowsAffected == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(struct {
			Error  string `json:"error"`
			Status int    `json:"status"`
		}{Error: "User not found to update", Status: http.StatusNotFound})
		return
	}

	json.NewEncoder(w).Encode(struct {
		Message string `json:"message"`
		Status  int    `json:"status"`
	}{
		Message: "Usuário atualizado com sucesso",
		Status:  http.StatusOK,
	})
}

func banksGetHandler(w http.ResponseWriter, r *http.Request) {
	ContentTypeJson(w)
	banks := models.GetBrazilianBanks()
	json.NewEncoder(w).Encode(banks)
}
