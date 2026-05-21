package utils

import (
	"context"

	"github.com/creasty/defaults"
	"github.com/gofiber/fiber/v2"
	l "github.com/youorg/event-backend/logger"
)

// SetupRoute parses, defaults, and validates the request body.
func SetupRoute(c *fiber.Ctx, params interface{}) (context.Context, error) {
	ctx := c.UserContext()

	if params != nil {
		if err := c.BodyParser(params); err != nil {
			l.SLogger.Errorf("Could not bind request body: %v", err)
			return ctx, fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}

		if err := defaults.Set(params); err != nil {
			l.SLogger.Errorf("Error setting default values: %v", err)
			return ctx, fiber.NewError(fiber.StatusInternalServerError, "Failed to set default values")
		}

		if err := validate.Struct(params); err != nil {
			l.SLogger.Errorf("Field validation error: %v", err)
			return ctx, fiber.NewError(fiber.StatusBadRequest, "Validation failed: "+err.Error())
		}
	}

	return ctx, nil
}
