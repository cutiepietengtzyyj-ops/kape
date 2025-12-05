package models

import (
	"time"
)

type Product struct {
	ID            int
	Name          string
	Category      string
	Price         float64
	CurrentStock  int
	MinStockLevel int
	Barcode       string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
