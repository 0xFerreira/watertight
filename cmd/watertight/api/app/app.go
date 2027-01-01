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
	return &Surface{todos: t, users: u, tokens: auth.NewTokens(u, jwtSecret)}
}

func (s *Surface) Register(r fiber.Router) {
	r.Post("/sign-up", s.signUp)
	r.Post("/sign-in", s.signIn)

	r.Use(s.tokens.Require)
	r.Get("/me", s.getMe)
	r.Patch("/me", s.renameMe)
	r.Delete("/me", s.deleteMe)

	r.Get("/todos", s.listTodos)
	r.Post("/todos", s.createTodo)
	r.Get("/todos/:id", s.getTodo)
	r.Patch("/todos/:id", s.editTodo)
	r.Delete("/todos/:id", s.deleteTodo)
	r.Post("/todos/:id/retry", s.retryTodo)
	r.Post("/todos/:id/postpone", s.postponeTodo)
	r.Post("/todos/:id/assign", s.assignTodo)
	r.Post("/todos/:id/complete", s.completeTodo)
}
