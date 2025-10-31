package main

import (
	"log"
	"net/http"

	"github.com/gustavolubacheski/API/tree/main/API/database"
	"github.com/gustavolubacheski/API/tree/main/API/repositories"
	"github.com/gustavolubacheski/API/tree/main/API/routes"
	"github.com/gustavolubacheski/API/tree/main/API/services"
)

func main() {
	db := database.NewDBConnection()
	defer db.Close()

	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepo)

	router := routes.NewRouter(userService)

	log.Println("Servidor iniciado na port 8080...")
	http.ListenAndServe(":8080", router)
}
