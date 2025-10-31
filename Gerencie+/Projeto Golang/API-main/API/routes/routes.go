package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gustavolubacheski/API/tree/main/API/handlers"
	"github.com/gustavolubacheski/API/tree/main/API/middlewares"
	"github.com/gustavolubacheski/API/tree/main/API/services"
)

func NewRouter(userService services.UserService) *mux.Router {
	router := mux.NewRouter()

	authService := services.NewAuthService()
	authHandler := handlers.NewAuthHandler(*authService, userService)
	userHandler := handlers.NewUserHandler(userService)

	// Auth routes
	router.HandleFunc("/auth/register", authHandler.Register).Methods("POST")
	router.HandleFunc("/auth/login", authHandler.Login).Methods("POST")

	// User routes (protected)
	userRoutes := router.PathPrefix("/users").Subrouter()
	userRoutes.Use(middlewares.AuthMiddleware)
	userRoutes.HandleFunc("", userHandler.GetUsers).Methods("GET")
	userRoutes.HandleFunc("/{cpf_cnpj}", userHandler.GetUser).Methods("GET")
	userRoutes.HandleFunc("", userHandler.CreateUser).Methods("POST")
	userRoutes.HandleFunc("/{cpf_cnpj}", userHandler.UpdateUser).Methods("PUT")
	userRoutes.HandleFunc("/{cpf_cnpj}", userHandler.DeleteUser).Methods("DELETE")

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Apply middlewares
	router.Use(middlewares.LoggingMiddleware)
	router.Use(middlewares.ErrorMiddleware)

	return router
}
