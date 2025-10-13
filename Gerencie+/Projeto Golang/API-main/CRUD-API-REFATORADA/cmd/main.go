package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/controllers"
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/repositories"
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/services"
)

func initializeDBConnection() *sql.DB {
	// This logic is moved from models/db.go
	db, err := sql.Open("mysql", "root:123@tcp(localhost:3306)/crudgo")
	if err != nil {
		log.Fatal("Falha ao conectar a database:", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		log.Fatal("Falha ao fazer ping na database:", err)
	}

	log.Println("Conectado a database!")
	return db
}

// corsMiddleware adds CORS headers to all responses
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "3600")

		// Handle preflight OPTIONS request
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Call the next handler
		next.ServeHTTP(w, r)
	})
}

func main() {
	db := initializeDBConnection()
	defer db.Close()

	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(*userRepo)
	userHandler := controllers.NewUserHandler(userService)

	bankRepo := repositories.NewBankRepository()
	bankService := services.NewBankService(bankRepo)
	bankHandler := controllers.NewBankHandler(bankService)

	router := http.NewServeMux()
	router.HandleFunc("GET /users", userHandler.GetUsers)
	router.HandleFunc("GET /user/{cpf_cnpj}", userHandler.GetUser) // GET /user/123456789
	router.HandleFunc("GET /user", userHandler.GetUser)            // GET /user?cpf_cnpj=123456789 (backwards compatibility)
	router.HandleFunc("POST /users", userHandler.CreateUser)
	router.HandleFunc("PUT /user/{cpf_cnpj}", userHandler.UpdateUser)     // PUT /user/123456789
	router.HandleFunc("PUT /user", userHandler.UpdateUser)                // PUT /user?cpf_cnpj=123456789 (backwards compatibility)
	router.HandleFunc("DELETE /users/{cpf_cnpj}", userHandler.DeleteUser) // DELETE /users/123456789
	router.HandleFunc("DELETE /user/{cpf_cnpj}", userHandler.DeleteUser)  // DELETE /user/123456789
	router.HandleFunc("DELETE /user", userHandler.DeleteUser)             // DELETE /user?cpf_cnpj=123456789 (backwards compatibility)

	router.HandleFunc("GET /banks", bankHandler.GetBanks)

	// Add OPTIONS handler for preflight requests
	router.HandleFunc("OPTIONS /users", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	router.HandleFunc("OPTIONS /user", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	router.HandleFunc("OPTIONS /banks", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Apply CORS middleware to the router
	corsRouter := corsMiddleware(router)

	log.Println("Servidor iniciado na port 8080...")
	log.Println("CORS habilitado para todas as origens")
	http.ListenAndServe(":8080", corsRouter)
}
