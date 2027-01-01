package todos

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/services/todos/internal/store"
)

type DeleteParams struct {
	OwnerID uuid.UUID
	ID      uuid.UUID
}

//sumtype:decl
type DeleteError interface {
	error
	deleteError()
}

type DeleteNotFound struct{}

func (*DeleteNotFound) Error() string { return "todo not found" }
func (*DeleteNotFound) deleteError()  {}

type DeleteProcessing struct{}

func (*DeleteProcessing) Error() string { return "todo is being charged" }
func (*DeleteProcessing) deleteError()  {}

type DeleteConflict struct{}

func (*DeleteConflict) Error() string { return "todo changed meanwhile" }
func (*DeleteConflict) deleteError()  {}

type DeleteUnexpected struct{ Cause error }

func (e *DeleteUnexpected) Error() string { return e.Cause.Error() }
func (e *DeleteUnexpected) Unwrap() error { return e.Cause }
func (*DeleteUnexpected) deleteError()    {}

func (s *Service) Delete(ctx context.Context, p *DeleteParams) DeleteError {
	row, err := store.GetTodoToDelete(ctx, s.db, p.OwnerID, p.ID)
	if errors.Is(err, store.ErrTodoNotFound) {
		return &DeleteNotFound{}
	}
	if err != nil {
		return &DeleteUnexpected{fmt.Errorf("delete: %w", err)}
	}
	if row.Status == store.TodoProcessing {
		return &DeleteProcessing{}
	}
	err = store.DeleteTodo(ctx, s.db, p.OwnerID, p.ID)
	if errors.Is(err, store.ErrTodoChanged) {
		return &DeleteConflict{}
	}
	if err != nil {
		return &DeleteUnexpected{fmt.Errorf("delete: %w", err)}
	}
	return nil
}
