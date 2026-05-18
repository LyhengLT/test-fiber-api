package main

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

func listDestinations(c fiber.Ctx) error {
	country := c.Query("country")
	maxCostStr := c.Query("max_cost")

	var result []Destination

	switch {
	case country != "":
		result = filterByCountry(country)
	case maxCostStr != "":
		maxCost, err := strconv.ParseFloat(maxCostStr, 64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(APIResponse{
				Success: false,
				Error:   "max_cost must be a number",
			})
		}
		result = filterByMaxCost(maxCost)
	default:
		result = getAllDestinations()
	}
	return c.JSON(APIResponse{
		Success: true,
		Data:    result,
		Count:   len(result),
	})
}

func getDestination(c fiber.Ctx) error {
	idStr := c.Params("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(APIResponse{
			Success: false,
			Error:   "id must be an integer",
		})
	}

	dest, found := getDestinationByID(id)
	if !found {
		return c.Status(fiber.StatusNotFound).JSON(APIResponse{
			Success: false,
			Error:   "destination not found",
		})
	}

	return c.JSON(APIResponse{
		Success: true,
		Data:    dest,
	})
}

func createDestinationHandler(c fiber.Ctx) error {
	// c.Bind() parses the request body into the struct
	// It reads Content-Type and handles JSON, form, XML automatically
	var input CreateDestinationInput
	if err := c.Bind().JSON(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(APIResponse{
			Success: false,
			Error:   "invalid request body: " + err.Error(),
		})
	}

	// Basic presence validation — block 3 replaces this with go-playground/validator
	if input.Name == "" || input.Country == "" {
		return c.Status(fiber.StatusBadRequest).JSON(APIResponse{
			Success: false,
			Error:   "name and country are required",
		})
	}

	dest := createDestination(input)

	// 201 Created — correct status for a successful POST that creates a resource
	return c.Status(fiber.StatusCreated).JSON(APIResponse{
		Success: true,
		Data:    dest,
	})
}

func updateDestinationHandler(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(APIResponse{
			Success: false,
			Error:   "id must be an integer",
		})
	}

	var input CreateDestinationInput
	if err := c.Bind().JSON(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(APIResponse{
			Success: false,
			Error:   "invalid request body: " + err.Error(),
		})
	}

	dest, found := updateDestination(id, input)
	if !found {
		return c.Status(fiber.StatusNotFound).JSON(APIResponse{
			Success: false,
			Error:   "destination not found",
		})
	}

	return c.JSON(APIResponse{
		Success: true,
		Data:    dest,
	})
}

func deleteDestinationHandler(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(APIResponse{
			Success: false,
			Error:   "id must be an integer",
		})
	}

	// find and remove from slice
	for i, d := range destinations {
		if d.ID == id {
			destinations = append(destinations[:i], destinations[i+1:]...)
			// 204 No Content — success with nobody
			return c.SendStatus(fiber.StatusNoContent)
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(APIResponse{
		Success: false,
		Error:   "destination not found",
	})
}
