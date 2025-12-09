package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"go-fiber-login-redis/internal/config"
	"go-fiber-login-redis/internal/router"
)

func main() {
	config.InitRedis()

	app := fiber.New()

	router.SetupRoutes(app)

	log.Fatal(app.Listen(":3000"))
}