package todos

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/services/todos/internal/store"
)

type CreateParams struct {
	// Chosen by the client, so a request sent twice makes one todo and one charge.
	ID      uuid.UUID
	OwnerID uuid.UUID
	Title   string
}

type CreateResult struct{ Status Status }

//sumtype:decl
type CreateError interface {
	error
	createError()
}

type CreateIDTaken struct{}

func (*CreateIDTaken) Error() string { return "id belongs to another todo" }
func (*CreateIDTaken) createError()  {}

type CreateUnexpected struct{ Cause error }

func (e *CreateUnexpected) Error() string { return e.Cause.Error() }
func (e *CreateUnexpected) Unwrap() error { return e.Cause }
func (*CreateUnexpected) createError()    {}

func (s *Service) Create(ctx context.Context, p *CreateParams) (*CreateResult, CreateError) {
	// Not the column's default: a rule reads it against this clock.
	row := &store.InsertTodoRow{ID: p.ID, OwnerID: p.OwnerID, Title: p.Title, ChargeID: uuid.NewV7(), CreatedAt: s.now()}
	err := store.InsertTodo(ctx, s.db, row)
	if err == nil {
		return &CreateResult{Status: StatusProcessing}, nil
	}
	if !errors.Is(err, store.ErrTodoExists) {
		return nil, &CreateUnexpected{fmt.Errorf("create todo: %w", err)}
	}
	existing, err := store.GetCreatedTodo(ctx, s.db, p.OwnerID, p.ID)
	if errors.Is(err, store.ErrTodoNotFound) {
		return nil, &CreateIDTaken{}
	}
	if err != nil {
		return nil, &CreateUnexpected{fmt.Errorf("create todo again: %w", err)}
	}
	return &CreateResult{Status: toStatus(existing.Status)}, nil
}
