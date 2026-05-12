package handlers

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func WriteError(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(ErrorResponse{Error: msg})
}

func ErrorHandler(log *slog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		if fe, ok := err.(*fiber.Error); ok {
			return WriteError(c, fe.Code, fe.Message)
		}
		log.Error("internal error",
			"err", err,
			"method", c.Method(),
			"path", c.Path(),
		)
		return WriteError(c, fiber.StatusInternalServerError, "internal server error")
	}
}
