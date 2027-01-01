package todos

import (
	"context"
	"fmt"
	"uuid"

	"watertight/internal/services/todos/internal/store"
)

type CreateParams struct {
	OwnerID uuid.UUID
	Title   string
}

type CreateResult struct{ ID uuid.UUID }

//sumtype:decl
type CreateError interface {
	error
	createError()
}

type CreateUnexpected struct{ Cause error }

func (e *CreateUnexpected) Error() string { return e.Cause.Error() }
func (e *CreateUnexpected) Unwrap() error { return e.Cause }
func (*CreateUnexpected) createError()    {}

func (s *Service) Create(ctx context.Context, p *CreateParams) (*CreateResult, CreateError) {
	// Not the column's default: a rule reads it against this clock.
	row := &store.InsertTodoRow{ID: uuid.NewV7(), OwnerID: p.OwnerID, Title: p.Title, CreatedAt: s.now()}
	if err := store.InsertTodo(ctx, s.db, row); err != nil {
		return nil, &CreateUnexpected{fmt.Errorf("create todo: %w", err)}
	}
	return &CreateResult{ID: row.ID}, nil
}
