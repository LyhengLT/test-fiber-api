package main

import (
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

func requireAuth(c fiber.Ctx) error {
	authHeader := c.Get("Authorization")

	if !strings.HasPrefix(authHeader, "Bearer ") {
		return c.Status(fiber.StatusUnauthorized).JSON(APIResponse{
			Success: false,
			Error:   "missing or malformed Authorization header",
		})
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")

	validToken := os.Getenv("API_TOKEN")
	if validToken == "" {
		validToken = "dev-secret-token"
	}

	if token != validToken {
		return c.Status(fiber.StatusUnauthorized).JSON(APIResponse{
			Success: false,
			Error:   "invalid token",
		})
	}

	c.Locals("userID", 1)
	c.Locals("userRole", "admin")

	return c.Next()
}

func requestTimer(c fiber.Ctx) error {
	start := time.Now()
	err := c.Next()
	c.Set("X-Response-Time", time.Since(start).String())
	return err
}
