package todos

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/services/todos/internal/store"
)

type EditParams struct {
	OwnerID uuid.UUID
	ID      uuid.UUID
	Title   string
}

//sumtype:decl
type EditError interface {
	error
	editError()
}

type EditNotFound struct{}

func (*EditNotFound) Error() string { return "todo not found" }
func (*EditNotFound) editError()    {}

type EditNotOpen struct{}

func (*EditNotOpen) Error() string { return "todo not paid for or already done" }
func (*EditNotOpen) editError()    {}

type EditConflict struct{}

func (*EditConflict) Error() string { return "todo changed meanwhile" }
func (*EditConflict) editError()    {}

type EditUnexpected struct{ Cause error }

func (e *EditUnexpected) Error() string { return e.Cause.Error() }
func (e *EditUnexpected) Unwrap() error { return e.Cause }
func (*EditUnexpected) editError()      {}

func (s *Service) Edit(ctx context.Context, p *EditParams) EditError {
	row, err := store.GetTodoToEdit(ctx, s.db, p.OwnerID, p.ID)
	if errors.Is(err, store.ErrTodoNotFound) {
		return &EditNotFound{}
	}
	if err != nil {
		return &EditUnexpected{fmt.Errorf("edit: %w", err)}
	}
	if !row.Open {
		return &EditNotOpen{}
	}
	err = store.EditTodo(ctx, s.db, p.OwnerID, p.ID, p.Title)
	if errors.Is(err, store.ErrTodoChanged) {
		return &EditConflict{}
	}
	if err != nil {
		return &EditUnexpected{fmt.Errorf("edit: %w", err)}
	}
	return nil
}
