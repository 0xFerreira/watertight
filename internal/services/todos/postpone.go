package todos

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"watertight/internal/services/todos/internal/rules"
	"watertight/internal/services/todos/internal/store"
)

type PostponeParams struct {
	HolderID uuid.UUID
	ID       uuid.UUID
	To       time.Time
}

//sumtype:decl
type PostponeError interface {
	error
	postponeError()
}

type PostponeNotFound struct{}

func (*PostponeNotFound) Error() string  { return "todo not found" }
func (*PostponeNotFound) postponeError() {}

type PostponeNotOpen struct{}

func (*PostponeNotOpen) Error() string  { return "todo not paid for or already done" }
func (*PostponeNotOpen) postponeError() {}

type PostponeTooFar struct{}

func (*PostponeTooFar) Error() string  { return "too long a delay" }
func (*PostponeTooFar) postponeError() {}

type PostponeConflict struct{}

func (*PostponeConflict) Error() string  { return "todo changed meanwhile" }
func (*PostponeConflict) postponeError() {}

type PostponeUnexpected struct{ Cause error }

func (e *PostponeUnexpected) Error() string { return e.Cause.Error() }
func (e *PostponeUnexpected) Unwrap() error { return e.Cause }
func (*PostponeUnexpected) postponeError()  {}

func (s *Service) Postpone(ctx context.Context, p *PostponeParams) PostponeError {
	row, err := store.GetTodoToPostpone(ctx, s.db, p.HolderID, p.ID)
	if errors.Is(err, store.ErrTodoNotFound) {
		return &PostponeNotFound{}
	}
	if err != nil {
		return &PostponeUnexpected{fmt.Errorf("postpone: %w", err)}
	}
	if !row.Open {
		return &PostponeNotOpen{}
	}
	if !rules.CanPostpone(s.now(), p.To, row.Delays) {
		return &PostponeTooFar{}
	}
	err = store.PostponeTodo(ctx, s.db, p.HolderID, p.ID, p.To, row.Delays)
	if errors.Is(err, store.ErrTodoChanged) {
		return &PostponeConflict{}
	}
	if err != nil {
		return &PostponeUnexpected{fmt.Errorf("postpone: %w", err)}
	}
	return nil
}
