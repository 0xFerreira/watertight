package todos

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/services/todos/internal/rules"
	"watertight/internal/services/todos/internal/store"
)

type CompleteParams struct {
	HolderID uuid.UUID
	ID       uuid.UUID
}

//sumtype:decl
type CompleteError interface {
	error
	completeError()
}

type CompleteNotFound struct{}

func (*CompleteNotFound) Error() string  { return "todo not found" }
func (*CompleteNotFound) completeError() {}

type CompleteNotOpen struct{}

func (*CompleteNotOpen) Error() string  { return "todo not paid for or already done" }
func (*CompleteNotOpen) completeError() {}

type CompleteTooSoon struct{}

func (*CompleteTooSoon) Error() string  { return "completed too soon" }
func (*CompleteTooSoon) completeError() {}

type CompleteConflict struct{}

func (*CompleteConflict) Error() string  { return "todo changed meanwhile" }
func (*CompleteConflict) completeError() {}

type CompleteUnexpected struct{ Cause error }

func (e *CompleteUnexpected) Error() string { return e.Cause.Error() }
func (e *CompleteUnexpected) Unwrap() error { return e.Cause }
func (*CompleteUnexpected) completeError()  {}

func (s *Service) Complete(ctx context.Context, p *CompleteParams) CompleteError {
	row, err := store.GetTodoToComplete(ctx, s.db, p.HolderID, p.ID)
	if errors.Is(err, store.ErrTodoNotFound) {
		return &CompleteNotFound{}
	}
	if err != nil {
		return &CompleteUnexpected{fmt.Errorf("complete: %w", err)}
	}
	if !row.Open {
		return &CompleteNotOpen{}
	}
	now := s.now()
	if !rules.CanComplete(row.CreatedAt, now) {
		return &CompleteTooSoon{}
	}
	err = store.CompleteTodo(ctx, s.db, p.HolderID, p.ID, now)
	if errors.Is(err, store.ErrTodoChanged) {
		return &CompleteConflict{}
	}
	if err != nil {
		return &CompleteUnexpected{fmt.Errorf("complete: %w", err)}
	}
	return nil
}
