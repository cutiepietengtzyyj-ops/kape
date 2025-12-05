package main

import (
	"fmt"
	"inventory_backend/config"
	"inventory_backend/routes"
	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Initialize the database
	if err := config.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer config.DB.Close()

	app := fiber.New()

	// Setup routes
	routes.SetupRoutes(app)

	// Start server
	port := 8080
	fmt.Printf("Server running on http://localhost:%d\n", port)
	if err := app.Listen(fmt.Sprintf(":%d", port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
