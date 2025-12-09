package handlers

import (
	"github.com/gofiber/fiber/v2"
	"go-fiber-login-redis/internal/repository"
	"go-fiber-login-redis/internal/utils"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password`
}

func Login(c *fiber.Ctx) error {
	var req LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	user, err := repository.GetUserByUsername(req.Username)
	if err ! = nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	hashed := utils.Sha1Hash(req.Password)
	if hashed ! = user.Password {
		return c.Status(401).JSON(fiber.Map{
			"error": "Invalid password",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Login successful",
		"realname": user.Realname,
		"email": user.Email,
	})

}

