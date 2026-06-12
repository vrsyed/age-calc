package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/example/user-api/internal/handler"
)

// RegisterRoutes wires up all application routes onto the given fiber app.
func RegisterRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	users := app.Group("/users")

	users.Post("/", userHandler.CreateUser)
	users.Get("/", userHandler.ListUsers)
	users.Get("/:id", userHandler.GetUser)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)
}
