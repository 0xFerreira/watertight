package todos

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"watertight/internal/services/todos/internal/store"
)

type GetParams struct {
	ReaderID uuid.UUID
	ID       uuid.UUID
}

type GetResult struct {
	ID         uuid.UUID
	AssigneeID *uuid.UUID
	Title      string
	Status     Status
	DueAt      *time.Time
	Done       bool
}

//sumtype:decl
type GetError interface {
	error
	getError()
}

type GetNotFound struct{}

func (*GetNotFound) Error() string { return "todo not found" }
func (*GetNotFound) getError()     {}

type GetUnexpected struct{ Cause error }

func (e *GetUnexpected) Error() string { return e.Cause.Error() }
func (e *GetUnexpected) Unwrap() error { return e.Cause }
func (*GetUnexpected) getError()       {}

func (s *Service) Get(ctx context.Context, p *GetParams) (*GetResult, GetError) {
	row, err := store.GetTodo(ctx, s.db, p.ReaderID, p.ID)
	if errors.Is(err, store.ErrTodoNotFound) {
		return nil, &GetNotFound{}
	}
	if err != nil {
		return nil, &GetUnexpected{fmt.Errorf("get todo: %w", err)}
	}
	return toGetResult(row), nil
}

func toGetResult(r *store.GetTodoRow) *GetResult {
	return &GetResult{ID: r.ID, AssigneeID: r.AssigneeID, Title: r.Title, Status: toStatus(r.Status), DueAt: r.DueAt, Done: r.DoneAt != nil}
}
