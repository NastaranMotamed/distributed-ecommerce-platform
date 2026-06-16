package db

import (
	"database/sql"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewDB(url string) *sql.DB {
	db, err := sql.Open("pgx", url)
	if err != nil {
		log.Fatal(err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)   // Maximum number of open connections
	db.SetMaxIdleConns(5)    // Maximum number of connections in idle state
	db.SetConnMaxLifetime(0) // Connections have unlimited lifetime

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	return db
}
