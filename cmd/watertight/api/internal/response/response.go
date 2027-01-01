package response

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"watertight/cmd/watertight/api/internal/parameters"
)

type envelope struct {
	Status string `json:"status"`
	Code   int    `json:"code,omitempty"`
	Reason string `json:"reason,omitempty"`
	Data   any    `json:"data,omitempty"`

	Pagination *pagination `json:"pagination,omitempty"`
}

type pagination struct {
	// Null on the last page.
	NextCursor *parameters.Cursor `json:"nextCursor"`
}

func Success(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusOK).JSON(envelope{Status: "success", Data: data})
}

// Page answers a list. A nil next means this is the last page.
func Page(c *fiber.Ctx, data any, next *parameters.Cursor) error {
	return c.Status(fiber.StatusOK).JSON(envelope{Status: "success", Data: data, Pagination: &pagination{NextCursor: next}})
}

// InvalidParam answers an error from parameters.Parse.
func InvalidParam(c *fiber.Ctx, err error) error {
	invalid, ok := errors.AsType[*parameters.Invalid](err)
	if !ok {
		return InternalError(c, err)
	}
	return c.Status(fiber.StatusBadRequest).
		JSON(envelope{Status: "fail", Code: fiber.StatusBadRequest, Reason: "INVALID_PARAM", Data: fiber.Map{"field": invalid.Name}})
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
