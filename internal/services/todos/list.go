package todos

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"watertight/internal/services/todos/internal/store"
)

const pageSize = 50

type ListParams struct {
	ReaderID uuid.UUID
	// The last id of the page before, nil for the first.
	Before *uuid.UUID
}

type ListResult struct {
	ID         uuid.UUID
	AssigneeID *uuid.UUID
	Title      string
	Status     Status
	DueAt      *time.Time
	Done       bool
}

//sumtype:decl
type ListError interface {
	error
	listError()
}

type ListUnexpected struct{ Cause error }

func (e *ListUnexpected) Error() string { return e.Cause.Error() }
func (e *ListUnexpected) Unwrap() error { return e.Cause }
func (*ListUnexpected) listError()      {}

func (s *Service) List(ctx context.Context, p *ListParams) ([]ListResult, ListError) {
	rows, err := store.ListTodos(ctx, s.db, p.ReaderID, p.Before, pageSize)
	if err != nil {
		return nil, &ListUnexpected{fmt.Errorf("list todos: %w", err)}
	}
	out := make([]ListResult, len(rows))
	for i, r := range rows {
		out[i] = ListResult{ID: r.ID, AssigneeID: r.AssigneeID, Title: r.Title, Status: toStatus(r.Status), DueAt: r.DueAt, Done: r.DoneAt != nil}
	}
	return out, nil
}
