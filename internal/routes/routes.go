package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aiynx-solutions/user-api/internal/handler"
)

func SetupRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	// User routes
	users := app.Group("/users")
	users.Post("", userHandler.CreateUser)
	users.Get("", userHandler.ListUsers)
	users.Get("/:id", userHandler.GetUserByID)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})
}

