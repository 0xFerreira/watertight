package todos

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"watertight/internal/services/todos/internal/store"
)

type ListParams struct {
	ReaderID uuid.UUID
	// Nil means any.
	Status *Status
	Done   *bool
	// Where the page before ended, nil for the first.
	After *ListCursor
	Limit int
}

type ListCursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

type ListResult struct {
	Todos []ListTodo
	// Nil on the last page.
	Next *ListCursor
}

type ListTodo struct {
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

func (s *Service) List(ctx context.Context, p *ListParams) (*ListResult, ListError) {
	// One more than asked tells whether there is a next page.
	filter := &store.ListTodosFilter{ReaderID: p.ReaderID, Done: p.Done, After: (*store.ListTodosCursor)(p.After), Limit: p.Limit + 1}
	if p.Status != nil {
		filter.Status = new(fromStatus(*p.Status))
	}
	rows, err := store.ListTodos(ctx, s.db, filter)
	if err != nil {
		return nil, &ListUnexpected{fmt.Errorf("list todos: %w", err)}
	}
	res := &ListResult{}
	if len(rows) > p.Limit {
		rows = rows[:p.Limit]
		last := rows[p.Limit-1]
		res.Next = &ListCursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	res.Todos = make([]ListTodo, len(rows))
	for i, r := range rows {
		res.Todos[i] = ListTodo{ID: r.ID, AssigneeID: r.AssigneeID, Title: r.Title, Status: toStatus(r.Status), DueAt: r.DueAt, Done: r.DoneAt != nil}
	}
	return res, nil
}
