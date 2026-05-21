package utils

import "github.com/gofiber/fiber/v2"

func DefaultCustomStatusResponse(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(StatusResponse{
		Status:  false,
		Message: message,
	})
}

func SuccessResponse(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(DataResponse{
		Status:  true,
		Message: message,
		Data:    data,
	})
}

func CreatedResponse(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(DataResponse{
		Status:  true,
		Message: message,
		Data:    data,
	})
}
