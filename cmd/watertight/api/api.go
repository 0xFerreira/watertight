package api

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"watertight/cmd/watertight/api/app"
	"watertight/cmd/watertight/api/internal/response"
	"watertight/internal/services/todos"
	"watertight/internal/services/users"
)

type Dependencies struct {
	Todos *todos.Service
	Users *users.Service

	AppJWTSecret string
}

func New(d Dependencies) *fiber.App {
	a := fiber.New(fiber.Config{DisableStartupMessage: true, ErrorHandler: answerError})
	a.Use(recover.New())
	a.Get("/health", func(c *fiber.Ctx) error { return response.Success(c, nil) })
	app.New(d.Todos, d.Users, d.AppJWTSecret).Register(a.Group("/app/v1"))
	return a
}

// answerError covers what no handler answered: Fiber's own refusals and panics.
func answerError(c *fiber.Ctx, err error) error {
	var refused *fiber.Error
	if !errors.As(err, &refused) || refused.Code >= fiber.StatusInternalServerError {
		return response.InternalError(c, err)
	}
	switch refused.Code {
	case fiber.StatusNotFound:
		return response.NotFound(c, "NOT_FOUND")
	case fiber.StatusMethodNotAllowed:
		return response.Fail(c, refused.Code, "METHOD_NOT_ALLOWED")
	case fiber.StatusRequestEntityTooLarge:
		return response.Fail(c, refused.Code, "REQUEST_TOO_LARGE")
	}
	return response.Fail(c, refused.Code, "BAD_REQUEST")
}
