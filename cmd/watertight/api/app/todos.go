package app

import (
	"strings"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v2"

	"watertight/cmd/watertight/api/app/internal/auth"
	"watertight/cmd/watertight/api/internal/response"
	"watertight/internal/services/todos"
	"watertight/internal/services/users"
)

type getTodoResponse struct {
	ID         uuid.UUID  `json:"id"`
	AssigneeID *uuid.UUID `json:"assigneeId"`
	Title      string     `json:"title"`
	DueAt      *time.Time `json:"dueAt"`
	Done       bool       `json:"done"`
}

func (s *Surface) getTodo(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "INVALID_ID")
	}
	res, getErr := s.todos.Get(c.UserContext(), &todos.GetParams{ReaderID: auth.Caller(c), ID: id})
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
	return &getTodoResponse{ID: r.ID, AssigneeID: r.AssigneeID, Title: r.Title, DueAt: r.DueAt, Done: r.Done}
}

type createTodoRequest struct {
	Title string `json:"title"`
}

type createTodoResponse struct {
	ID uuid.UUID `json:"id"`
}

func (s *Surface) createTodo(c *fiber.Ctx) error {
	var req createTodoRequest
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Title) == "" {
		return response.BadRequest(c, "INVALID_BODY")
	}
	res, createErr := s.todos.Create(c.UserContext(), &todos.CreateParams{OwnerID: auth.Caller(c), Title: req.Title})
	switch createErr.(type) {
	case nil:
		return response.Created(c, &createTodoResponse{ID: res.ID})
	case *todos.CreateUnexpected:
		return response.InternalError(c, createErr)
	}
	panic("unreachable")
}

type postponeTodoRequest struct {
	To time.Time `json:"to"`
}

func (s *Surface) postponeTodo(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "INVALID_ID")
	}
	var req postponeTodoRequest
	if err := c.BodyParser(&req); err != nil || req.To.IsZero() {
		return response.BadRequest(c, "INVALID_BODY")
	}
	postponeErr := s.todos.Postpone(c.UserContext(), &todos.PostponeParams{HolderID: auth.Caller(c), ID: id, To: req.To})
	switch postponeErr.(type) {
	case nil:
		return response.Success(c, nil)
	case *todos.PostponeNotFound:
		return response.NotFound(c, "TODO_NOT_FOUND")
	case *todos.PostponeTooFar:
		return response.Conflict(c, "POSTPONE_TOO_FAR")
	case *todos.PostponeConflict:
		return response.Conflict(c, "TODO_CHANGED")
	case *todos.PostponeUnexpected:
		return response.InternalError(c, postponeErr)
	}
	panic("unreachable")
}

type assignTodoRequest struct {
	UserID uuid.UUID `json:"userId"`
}

func (s *Surface) assignTodo(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "INVALID_ID")
	}
	var req assignTodoRequest
	if err := c.BodyParser(&req); err != nil || req.UserID == uuid.Nil() {
		return response.BadRequest(c, "INVALID_BODY")
	}
	_, userErr := s.users.Get(c.UserContext(), &users.GetParams{ID: req.UserID})
	switch userErr.(type) {
	case nil:
	case *users.GetNotFound:
		return response.NotFound(c, "USER_NOT_FOUND")
	case *users.GetUnexpected:
		return response.InternalError(c, userErr)
	}
	assignErr := s.todos.Assign(c.UserContext(), &todos.AssignParams{HolderID: auth.Caller(c), ID: id, To: req.UserID})
	switch assignErr.(type) {
	case nil:
		return response.Success(c, nil)
	case *todos.AssignNotFound:
		return response.NotFound(c, "TODO_NOT_FOUND")
	case *todos.AssignPingPong:
		return response.Conflict(c, "ASSIGN_PING_PONG")
	case *todos.AssignConflict:
		return response.Conflict(c, "TODO_CHANGED")
	case *todos.AssignUnexpected:
		return response.InternalError(c, assignErr)
	}
	panic("unreachable")
}

func (s *Surface) completeTodo(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "INVALID_ID")
	}
	completeErr := s.todos.Complete(c.UserContext(), &todos.CompleteParams{HolderID: auth.Caller(c), ID: id})
	switch completeErr.(type) {
	case nil:
		return response.Success(c, nil)
	case *todos.CompleteNotFound:
		return response.NotFound(c, "TODO_NOT_FOUND")
	case *todos.CompleteTooSoon:
		return response.Conflict(c, "COMPLETE_TOO_SOON")
	case *todos.CompleteConflict:
		return response.Conflict(c, "TODO_CHANGED")
	case *todos.CompleteUnexpected:
		return response.InternalError(c, completeErr)
	}
	panic("unreachable")
}
