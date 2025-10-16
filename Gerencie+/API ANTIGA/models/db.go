package models

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

const (
	DRIVER   = "mysql"
	DBNAME   = "apicrud"
	USER     = "root"
	PASSWORD = "root"
)

var db *sql.DB

func InitDB() {
	var err error
	URL := fmt.Sprintf("%s:%s@tcp(localhost:3306)/%s", USER, PASSWORD, DBNAME)
	db, err = sql.Open(DRIVER, URL)
	if err != nil {
		log.Fatal("failed to open db connection:", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("failed to ping db:", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	// Check if the index already exists
	var indexExists int
	query := `SELECT COUNT(1) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = 'users' AND INDEX_NAME = 'idx_cpf_cnpj'`
	err = db.QueryRow(query, DBNAME).Scan(&indexExists)
	if err != nil {
		log.Fatal("failed to check for index:", err)
	}

	if indexExists == 0 {
		// Execute schema.sql to create the index
		schema, err := ioutil.ReadFile("./models/schema.sql")
		if err != nil {
			log.Fatal("failed to read schema.sql:", err)
		}

		_, err = db.Exec(string(schema))
		if err != nil {
			log.Fatal("failed to execute schema.sql:", err)
		}
	}
}

func Connect() *sql.DB {
	return db
}
