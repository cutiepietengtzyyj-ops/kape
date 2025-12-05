package routes

import (
	"inventory_backend/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	auth := app.Group("/auth")
	{
		auth.Post("/signup", controllers.Signup)
		auth.Post("/login", controllers.Login)
	}

	product := app.Group("/products")
	{
		product.Post("/", controllers.AddProduct)
		product.Get("/:id", controllers.ViewProduct)
		product.Put("/:id", controllers.EditProduct)
		product.Delete("/:id", controllers.RemoveProduct)
		product.Get("/search", controllers.SearchProducts)
	}
}
