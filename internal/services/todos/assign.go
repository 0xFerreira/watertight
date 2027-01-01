package todos

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/services/todos/internal/rules"
	"watertight/internal/services/todos/internal/store"
)

type AssignParams struct {
	HolderID uuid.UUID
	ID       uuid.UUID
	To       uuid.UUID
}

//sumtype:decl
type AssignError interface {
	error
	assignError()
}

type AssignNotFound struct{}

func (*AssignNotFound) Error() string { return "todo not found" }
func (*AssignNotFound) assignError()  {}

type AssignNotOpen struct{}

func (*AssignNotOpen) Error() string { return "todo not paid for or already done" }
func (*AssignNotOpen) assignError()  {}

type AssignPingPong struct{}

func (*AssignPingPong) Error() string { return "back to who gave it" }
func (*AssignPingPong) assignError()  {}

type AssignConflict struct{}

func (*AssignConflict) Error() string { return "todo changed meanwhile" }
func (*AssignConflict) assignError()  {}

type AssignUnexpected struct{ Cause error }

func (e *AssignUnexpected) Error() string { return e.Cause.Error() }
func (e *AssignUnexpected) Unwrap() error { return e.Cause }
func (*AssignUnexpected) assignError()    {}

func (s *Service) Assign(ctx context.Context, p *AssignParams) AssignError {
	row, err := store.GetTodoToAssign(ctx, s.db, p.HolderID, p.ID)
	if errors.Is(err, store.ErrTodoNotFound) {
		return &AssignNotFound{}
	}
	if err != nil {
		return &AssignUnexpected{fmt.Errorf("assign: %w", err)}
	}
	if !row.Open {
		return &AssignNotOpen{}
	}
	if !rules.CanAssign(p.HolderID, p.To, row.GivenBy) {
		return &AssignPingPong{}
	}
	err = store.AssignTodo(ctx, s.db, p.HolderID, p.ID, p.To, row.GivenBy)
	if errors.Is(err, store.ErrTodoChanged) {
		return &AssignConflict{}
	}
	if err != nil {
		return &AssignUnexpected{fmt.Errorf("assign: %w", err)}
	}
	return nil
}
