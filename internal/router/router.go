package router

import (
	"github.com/gofiber/fiber/v2"
	"go-fiber-login-redis/internal/handlers"
)

func SetupRoutes(app *fiber.App) {
	app.Post("/login", handlers.Login)
}