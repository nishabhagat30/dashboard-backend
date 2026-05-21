package middleware

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v2"
	l "github.com/youorg/event-backend/logger"
)

func HandleAuthError(ctx context.Context, c *fiber.Ctx, errType string, statusCode int, message string, err error) error {
	l.SLogger.Errorw("Auth error",
		"type", errType,
		"message", message,
		"error", err,
	)
	_ = ctx
	return c.Status(statusCode).JSON(fiber.Map{
		"status":  false,
		"message": message,
		"error":   errType,
	})
}

func HandleUnauthorized(c *fiber.Ctx, message string) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"status":  false,
		"message": message,
	})
}

func HandleForbidden(c *fiber.Ctx) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"status":  false,
		"message": "You do not have permission to access this resource",
	})
}

// RequireRoles returns a middleware that allows only the specified roles
func RequireRoles(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		roleName, ok := ctx.Value(RoleNameKey).(string)
		if !ok || roleName == "" {
			return HandleAuthError(ctx, c, "MissingRole", fiber.StatusUnauthorized,
				"Unable to determine user role", errors.New("role not in context"))
		}
		for _, r := range allowedRoles {
			if roleName == r {
				return c.Next()
			}
		}
		return HandleForbidden(c)
	}
}
