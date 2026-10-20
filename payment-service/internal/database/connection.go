package database

import (
	"context"
	"database/sql"
	"net"
	"net/url"

	"payment-service/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewDB(ctx context.Context, cfg config.Config) (*sql.DB, error) {
	dsn := cfg.DBURL
	if dsn == "" {
		u := &url.URL{Scheme: "postgres", User: url.UserPassword(cfg.DBUser, cfg.DBPassword), Host: net.JoinHostPort(cfg.DBHost, cfg.DBPort), Path: "/" + cfg.DBName}
		query := url.Values{"sslmode": []string{cfg.DBSSLMode}}
		u.RawQuery = query.Encode()
		dsn = u.String()
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
