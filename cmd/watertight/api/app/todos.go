package app

import (
	"errors"
	"strings"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v2"

	"watertight/cmd/watertight/api/app/internal/auth"
	"watertight/cmd/watertight/api/internal/parameters"
	"watertight/cmd/watertight/api/internal/response"
	"watertight/internal/services/todos"
	"watertight/internal/services/users"
)

type getTodoResponse struct {
	ID         uuid.UUID  `json:"id"`
	AssigneeID *uuid.UUID `json:"assigneeId"`
	Title      string     `json:"title"`
	Status     string     `json:"status"`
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
	return &getTodoResponse{ID: r.ID, AssigneeID: r.AssigneeID, Title: r.Title, Status: todoStatus(r.Status), DueAt: r.DueAt, Done: r.Done}
}

type createTodoRequest struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

type createTodoResponse struct {
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status"`
}

func (s *Surface) createTodo(c *fiber.Ctx) error {
	var req createTodoRequest
	if err := c.BodyParser(&req); err != nil || req.ID == uuid.Nil() || strings.TrimSpace(req.Title) == "" {
		return response.BadRequest(c, "INVALID_BODY")
	}
	res, createErr := s.todos.Create(c.UserContext(), &todos.CreateParams{ID: req.ID, OwnerID: auth.Caller(c), Title: req.Title})
	switch createErr.(type) {
	case nil:
		return response.Created(c, &createTodoResponse{ID: req.ID, Status: todoStatus(res.Status)})
	case *todos.CreateIDTaken:
		return response.Conflict(c, "TODO_ID_TAKEN")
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
	case *todos.PostponeNotOpen:
		return response.Conflict(c, "TODO_NOT_OPEN")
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
	case *todos.AssignNotOpen:
		return response.Conflict(c, "TODO_NOT_OPEN")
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
	case *todos.CompleteNotOpen:
		return response.Conflict(c, "TODO_NOT_OPEN")
	case *todos.CompleteTooSoon:
		return response.Conflict(c, "COMPLETE_TOO_SOON")
	case *todos.CompleteConflict:
		return response.Conflict(c, "TODO_CHANGED")
	case *todos.CompleteUnexpected:
		return response.InternalError(c, completeErr)
	}
	panic("unreachable")
}

func todoStatus(s todos.Status) string {
	switch s {
	case todos.StatusProcessing:
		return "processing"
	case todos.StatusActive:
		return "active"
	case todos.StatusRefused:
		return "refused"
	}
	panic("unreachable")
}

type listTodosRequest struct {
	Status *todoStatusParam `query:"status"`
	Done   *bool            `query:"done"`
}

type todoStatusParam todos.Status

func (p *todoStatusParam) UnmarshalText(text []byte) error {
	for _, s := range []todos.Status{todos.StatusProcessing, todos.StatusActive, todos.StatusRefused} {
		if todoStatus(s) == string(text) {
			*p = todoStatusParam(s)
			return nil
		}
	}
	return errors.New("unknown todo status")
}

type listTodosResponse struct {
	ID         uuid.UUID  `json:"id"`
	AssigneeID *uuid.UUID `json:"assigneeId"`
	Title      string     `json:"title"`
	Status     string     `json:"status"`
	DueAt      *time.Time `json:"dueAt"`
	Done       bool       `json:"done"`
}

func (s *Surface) listTodos(c *fiber.Ctx) error {
	var req listTodosRequest
	page, err := parameters.Parse(c, &req)
	if err != nil {
		return response.InvalidParam(c, err)
	}
	res, listErr := s.todos.List(c.UserContext(), &todos.ListParams{
		ReaderID: auth.Caller(c),
		Status:   (*todos.Status)(req.Status),
		Done:     req.Done,
		After:    (*todos.ListCursor)(page.Cursor),
		Limit:    int(page.Limit),
	})
	switch listErr.(type) {
	case nil:
		return response.Page(c, toListTodosResponse(res.Todos), (*parameters.Cursor)(res.Next))
	case *todos.ListUnexpected:
		return response.InternalError(c, listErr)
	}
	panic("unreachable")
}

func toListTodosResponse(list []todos.ListTodo) []listTodosResponse {
	out := make([]listTodosResponse, len(list))
	for i, r := range list {
		out[i] = listTodosResponse{ID: r.ID, AssigneeID: r.AssigneeID, Title: r.Title, Status: todoStatus(r.Status), DueAt: r.DueAt, Done: r.Done}
	}
	return out
}

type editTodoRequest struct {
	Title string `json:"title"`
}

func (s *Surface) editTodo(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "INVALID_ID")
	}
	var req editTodoRequest
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Title) == "" {
		return response.BadRequest(c, "INVALID_BODY")
	}
	editErr := s.todos.Edit(c.UserContext(), &todos.EditParams{OwnerID: auth.Caller(c), ID: id, Title: req.Title})
	switch editErr.(type) {
	case nil:
		return response.Success(c, nil)
	case *todos.EditNotFound:
		return response.NotFound(c, "TODO_NOT_FOUND")
	case *todos.EditNotOpen:
		return response.Conflict(c, "TODO_NOT_OPEN")
	case *todos.EditConflict:
		return response.Conflict(c, "TODO_CHANGED")
	case *todos.EditUnexpected:
		return response.InternalError(c, editErr)
	}
	panic("unreachable")
}

func (s *Surface) deleteTodo(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "INVALID_ID")
	}
	deleteErr := s.todos.Delete(c.UserContext(), &todos.DeleteParams{OwnerID: auth.Caller(c), ID: id})
	switch deleteErr.(type) {
	case nil:
		return response.Success(c, nil)
	case *todos.DeleteNotFound:
		return response.NotFound(c, "TODO_NOT_FOUND")
	case *todos.DeleteProcessing:
		return response.Conflict(c, "TODO_PROCESSING")
	case *todos.DeleteConflict:
		return response.Conflict(c, "TODO_CHANGED")
	case *todos.DeleteUnexpected:
		return response.InternalError(c, deleteErr)
	}
	panic("unreachable")
}

func (s *Surface) retryTodo(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "INVALID_ID")
	}
	retryErr := s.todos.Retry(c.UserContext(), &todos.RetryParams{OwnerID: auth.Caller(c), ID: id})
	switch retryErr.(type) {
	case nil:
		return response.Success(c, nil)
	case *todos.RetryNotFound:
		return response.NotFound(c, "TODO_NOT_FOUND")
	case *todos.RetryNotRefused:
		return response.Conflict(c, "TODO_NOT_REFUSED")
	case *todos.RetryConflict:
		return response.Conflict(c, "TODO_CHANGED")
	case *todos.RetryUnexpected:
		return response.InternalError(c, retryErr)
	}
	panic("unreachable")
}
