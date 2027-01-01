package todos

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/services/todos/internal/store"
)

type RetryParams struct {
	OwnerID uuid.UUID
	ID      uuid.UUID
}

//sumtype:decl
type RetryError interface {
	error
	retryError()
}

type RetryNotFound struct{}

func (*RetryNotFound) Error() string { return "todo not found" }
func (*RetryNotFound) retryError()   {}

type RetryNotRefused struct{}

func (*RetryNotRefused) Error() string { return "todo was not refused" }
func (*RetryNotRefused) retryError()   {}

type RetryConflict struct{}

func (*RetryConflict) Error() string { return "todo changed meanwhile" }
func (*RetryConflict) retryError()   {}

type RetryUnexpected struct{ Cause error }

func (e *RetryUnexpected) Error() string { return e.Cause.Error() }
func (e *RetryUnexpected) Unwrap() error { return e.Cause }
func (*RetryUnexpected) retryError()     {}

func (s *Service) Retry(ctx context.Context, p *RetryParams) RetryError {
	row, err := store.GetTodoToRetry(ctx, s.db, p.OwnerID, p.ID)
	if errors.Is(err, store.ErrTodoNotFound) {
		return &RetryNotFound{}
	}
	if err != nil {
		return &RetryUnexpected{fmt.Errorf("retry: %w", err)}
	}
	if row.Status != store.TodoRefused {
		return &RetryNotRefused{}
	}
	err = store.RetryTodo(ctx, s.db, p.OwnerID, p.ID, uuid.NewV7())
	if errors.Is(err, store.ErrTodoChanged) {
		return &RetryConflict{}
	}
	if err != nil {
		return &RetryUnexpected{fmt.Errorf("retry: %w", err)}
	}
	return nil
}
