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
	db, err := sql.Open("mysql", "root:root@tcp(localhost:3306)/apicrud")
	if err != nil {
		log.Fatal("Falha ao conectar a database:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Falha ao fazer ping na database:", err)
	}

	log.Println("Conectado a database!")
	return db
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "3600")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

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
	router.HandleFunc("GET /user/{cpf_cnpj}", userHandler.GetUser)
	router.HandleFunc("GET /user", userHandler.GetUser)
	router.HandleFunc("POST /users", userHandler.CreateUser)
	router.HandleFunc("PUT /user/{cpf_cnpj}", userHandler.UpdateUser)
	router.HandleFunc("PUT /user", userHandler.UpdateUser)
	router.HandleFunc("DELETE /users/{cpf_cnpj}", userHandler.DeleteUser)
	router.HandleFunc("DELETE /user/{cpf_cnpj}", userHandler.DeleteUser)
	router.HandleFunc("DELETE /user", userHandler.DeleteUser)

	router.HandleFunc("GET /banks", bankHandler.GetBanks)

	router.HandleFunc("OPTIONS /users", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	router.HandleFunc("OPTIONS /user", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	router.HandleFunc("OPTIONS /banks", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	corsRouter := corsMiddleware(router)

	log.Println("Servidor iniciado na port 8080...")
	log.Println("CORS habilitado para todas as origens")
	http.ListenAndServe(":8080", corsRouter)
}
