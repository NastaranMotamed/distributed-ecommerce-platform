package db

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func ConnectDB(dbURL string) (*sql.DB, error) {
	database, err := sql.Open("pgx", dbURL)
	if err != nil {
		return nil, err
	}

	// Configure connection pool
	database.SetMaxOpenConns(25)   // Maximum number of open connections
	database.SetMaxIdleConns(5)    // Maximum number of connections in idle state
	database.SetConnMaxLifetime(0) // Connections have unlimited lifetime

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := database.PingContext(ctx); err != nil {
		return nil, err
	}

	return database, nil
}
