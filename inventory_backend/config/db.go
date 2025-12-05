package config

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func InitDB() error {
	dbURL := os.Getenv("DATABASE_URL") // Make sure you set this in .env
	if dbURL == "" {
		dbURL = "postgres://postgres:pogi@localhost:5432/kape" // fallback
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		return fmt.Errorf("unable to connect to database: %v", err)
	}

	DB = pool
	return nil
}
