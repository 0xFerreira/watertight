package response

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

type envelope struct {
	Status string `json:"status"`
	Code   int    `json:"code,omitempty"`
	Reason string `json:"reason,omitempty"`
	Data   any    `json:"data,omitempty"`
}

func Success(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusOK).JSON(envelope{Status: "success", Data: data})
}

func Created(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusCreated).JSON(envelope{Status: "success", Data: data})
}

func BadRequest(c *fiber.Ctx, reason string) error {
	return Fail(c, fiber.StatusBadRequest, reason)
}

func Unauthorized(c *fiber.Ctx, reason string) error {
	return Fail(c, fiber.StatusUnauthorized, reason)
}

func NotFound(c *fiber.Ctx, reason string) error {
	return Fail(c, fiber.StatusNotFound, reason)
}

func Conflict(c *fiber.Ctx, reason string) error {
	return Fail(c, fiber.StatusConflict, reason)
}

func Fail(c *fiber.Ctx, status int, reason string) error {
	return c.Status(status).JSON(envelope{Status: "fail", Code: status, Reason: reason})
}

// InternalError logs err and never sends it: it can carry the database's words.
func InternalError(c *fiber.Ctx, err error) error {
	slog.ErrorContext(c.UserContext(), "request failed", "method", c.Method(), "path", c.Path(), "error", err)
	return c.Status(fiber.StatusInternalServerError).
		JSON(envelope{Status: "error", Code: fiber.StatusInternalServerError, Reason: "INTERNAL_ERROR"})
}
