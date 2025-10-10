package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/controllers"
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/repositories"
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/services"
)

func initializeDBConnection() *sql.DB {
	// This logic is moved from models/db.go
	db, err := sql.Open("mysql", "root:root@tcp(localhost:3306)/apicrud")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	return db
}

func main() {
	db := initializeDBConnection()
	defer db.Close()

	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(*userRepo)
	controllers := controllers.NewUserHandler(userService)

	router := http.NewServeMux()
	router.HandleFunc("GET /users", controllers.GetUsers)

	http.ListenAndServe(":8080", router)
}
