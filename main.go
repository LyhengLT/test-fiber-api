// main.go
package main

import (
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

func main() {
	app := fiber.New(fiber.Config{
		AppName:      "Nomads API v1",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(APIResponse{
				Success: false,
				Error:   err.Error(),
			})
		},
	})

	// ── 1. Recover ────────────────────────────────────────────────
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	// ── 2. Logger ─────────────────────────────────────────────────
	app.Use(logger.New(logger.Config{
		Format:     "[${time}] ${status} ${method} ${path} ${latency} — ${ip}\n",
		TimeFormat: "15:04:05",
	}))

	// ── 3. CORS ───────────────────────────────────────────────────
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: false,
	}))

	// ── 4. Rate Limiter ───────────────────────────────────────────
	app.Use(limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Minute,
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(APIResponse{
				Success: false,
				Error:   "rate limit exceeded — try again in a minute",
			})
		},
	}))

	// ── Health check — public, no auth ────────────────────────────
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// ── API group — auth + timing middleware applied here ─────────
	api := app.Group("/api")
	api.Use(requireAuth)
	api.Use(requestTimer)

	api.Get("/destinations", listDestinations)
	api.Get("/destinations/:id", getDestination)
	api.Post("/destinations", createDestinationHandler)
	api.Put("/destinations/:id", updateDestinationHandler)
	api.Delete("/destinations/:id", deleteDestinationHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server starting on :%s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}