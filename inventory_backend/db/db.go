package db

import (
	"context"
	"fmt"

	"inventory_backend/config"

	"github.com/jackc/pgx/v5"
)

// Insert executes an INSERT statement and returns the last inserted ID
func Insert(query string, args ...interface{}) (int, error) {
	var id int
	err := config.DB.QueryRow(context.Background(), query, args...).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert failed: %v", err)
	}
	return id, nil
}

// Exec executes a statement (UPDATE, DELETE) and returns rows affected
func Exec(query string, args ...interface{}) (int64, error) {
	cmdTag, err := config.DB.Exec(context.Background(), query, args...)
	if err != nil {
		return 0, fmt.Errorf("exec failed: %v", err)
	}
	return cmdTag.RowsAffected(), nil
}

// QueryRows executes a query returning multiple rows
func QueryRows(query string, args ...interface{}) (pgx.Rows, error) {
	rows, err := config.DB.Query(context.Background(), query, args...)
	if err != nil {
		return nil, fmt.Errorf("query failed: %v", err)
	}
	return rows, nil
}

// QueryRow scans a single row into the provided destinations
func QueryRow(query string, scanDest ...interface{}) error {
	return config.DB.QueryRow(context.Background(), query).Scan(scanDest...)
}
