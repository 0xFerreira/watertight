package app

import (
	"uuid"

	"github.com/gofiber/fiber/v2"

	"watertight/cmd/watertight/api/app/internal/auth"
	"watertight/cmd/watertight/api/internal/response"
	"watertight/internal/services/todos"
)

type getTodoResponse struct {
	ID         uuid.UUID  `json:"id"`
	AssigneeID *uuid.UUID `json:"assigneeId"`
	Title      string     `json:"title"`
	Done       bool       `json:"done"`
}

func (s *Surface) getTodo(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "INVALID_ID")
	}
	res, getErr := s.todos.Get(c.UserContext(), &todos.GetParams{OwnerID: auth.Caller(c), ID: id})
	switch getErr.(type) {
	case nil:
		return response.Success(c, toGetTodoResponse(res))
	case *todos.GetNotFound:
		return response.NotFound(c, "TODO_NOT_FOUND")
	case *todos.GetUnexpected:
		return response.InternalError(c, getErr)
	}
	panic("unreachable")
}

func toGetTodoResponse(r *todos.GetResult) *getTodoResponse {
	return &getTodoResponse{ID: r.ID, AssigneeID: r.AssigneeID, Title: r.Title, Done: r.Done}
}
