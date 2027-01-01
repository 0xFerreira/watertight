package app

import (
	"github.com/gofiber/fiber/v2"

	"watertight/cmd/watertight/api/app/internal/auth"
	"watertight/internal/services/todos"
	"watertight/internal/services/users"
)

type Surface struct {
	todos  *todos.Service
	users  *users.Service
	tokens *auth.Tokens
}

func New(t *todos.Service, u *users.Service, jwtSecret string) *Surface {
	return &Surface{todos: t, users: u, tokens: auth.NewTokens(jwtSecret)}
}

func (s *Surface) Register(r fiber.Router) {
	r.Post("/sign-in", s.signIn)

	r.Use(s.tokens.Require)
	r.Post("/todos", s.createTodo)
	r.Get("/todos/:id", s.getTodo)
	r.Post("/todos/:id/postpone", s.postponeTodo)
	r.Post("/todos/:id/assign", s.assignTodo)
	r.Post("/todos/:id/complete", s.completeTodo)
}
