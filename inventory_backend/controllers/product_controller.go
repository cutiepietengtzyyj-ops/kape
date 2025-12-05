package controllers

import (
	"inventory_backend/db"
	"inventory_backend/models"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

// AddProduct
func AddProduct(c *fiber.Ctx) error {
	var p models.Product
	if err := c.BodyParser(&p); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()

	query := `INSERT INTO products (name, category, price, current_stock, min_stock_level, barcode, created_at, updated_at)
			  VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`
	id, err := db.Insert(query, p.Name, p.Category, p.Price, p.CurrentStock, p.MinStockLevel, p.Barcode, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// assign id to product so it's used
	p.ID = id

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "product added", "product": p})
}

// RemoveProduct
func RemoveProduct(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	query := "DELETE FROM products WHERE id=$1"
	rows, err := db.Exec(query, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if rows == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "product not found"})
	}
	return c.JSON(fiber.Map{"message": "product removed"})
}

// ViewProduct
func ViewProduct(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid product ID"})
	}

	var p models.Product
	query := `SELECT id, name, category, price, current_stock, min_stock_level, barcode, created_at, updated_at
			  FROM products WHERE id=$1`

	// pass id as parameter to QueryRow
	err = db.QueryRow(query, &p.ID, &p.Name, &p.Category, &p.Price, &p.CurrentStock, &p.MinStockLevel, &p.Barcode, &p.CreatedAt, &p.UpdatedAt, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "product not found"})
	}

	return c.JSON(p)
}

// EditProduct
func EditProduct(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var p models.Product
	if err := c.BodyParser(&p); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	p.ID = id
	p.UpdatedAt = time.Now()

	query := `UPDATE products SET name=$1, category=$2, price=$3, current_stock=$4, min_stock_level=$5, barcode=$6, updated_at=$7 WHERE id=$8`
	rows, err := db.Exec(query, p.Name, p.Category, p.Price, p.CurrentStock, p.MinStockLevel, p.Barcode, p.UpdatedAt, p.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if rows == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "product not found"})
	}
	return c.JSON(fiber.Map{"message": "product updated"})
}

// SearchProducts
func SearchProducts(c *fiber.Ctx) error {
	q := c.Query("q")
	query := `SELECT id, name, category, price, current_stock, min_stock_level, barcode, created_at, updated_at
			  FROM products WHERE name ILIKE $1 OR category ILIKE $1 ORDER BY name`

	rows, err := db.QueryRows(query, "%"+q+"%")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.Price, &p.CurrentStock, &p.MinStockLevel, &p.Barcode, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		products = append(products, p)
	}

	return c.JSON(products)
}
