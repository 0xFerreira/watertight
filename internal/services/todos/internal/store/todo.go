package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"uuid"

	"github.com/jmoiron/sqlx"
)

var (
	ErrTodoNotFound = errors.New("todo row not found")
	ErrTodoChanged  = errors.New("todo row changed since it was read")
)

type GetTodoRow struct {
	ID         uuid.UUID  `db:"id"`
	AssigneeID *uuid.UUID `db:"assignee_id"`
	Title      string     `db:"title"`
	DueAt      *time.Time `db:"due_at"`
	DoneAt     *time.Time `db:"done_at"`
}

func GetTodo(ctx context.Context, q sqlx.ExtContext, readerID, id uuid.UUID) (*GetTodoRow, error) {
	var r GetTodoRow
	err := sqlx.GetContext(ctx, q, &r, `
		SELECT id, assignee_id, title, due_at, done_at
		FROM todos WHERE id = $1 AND (owner_id = $2 OR assignee_id = $2) AND deleted_at IS NULL`, id, readerID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTodoNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

type InsertTodoRow struct {
	ID        uuid.UUID
	OwnerID   uuid.UUID
	Title     string
	CreatedAt time.Time
}

func InsertTodo(ctx context.Context, q sqlx.ExtContext, r *InsertTodoRow) error {
	_, err := q.ExecContext(ctx, `
		INSERT INTO todos (id, owner_id, title, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $4)`, r.ID, r.OwnerID, r.Title, r.CreatedAt)
	return err
}

type GetTodoToPostponeRow struct {
	Delays int `db:"delays"`
}

func GetTodoToPostpone(ctx context.Context, q sqlx.ExtContext, holderID, id uuid.UUID) (*GetTodoToPostponeRow, error) {
	return getHeld[GetTodoToPostponeRow](ctx, q, `SELECT delays FROM todos`, holderID, id)
}

func PostponeTodo(ctx context.Context, q sqlx.ExtContext, holderID, id uuid.UUID, to time.Time, delays int) error {
	return changeOne(ctx, q, `
		UPDATE todos SET due_at = $3, delays = delays + 1, updated_at = now()
		WHERE id = $1 AND coalesce(assignee_id, owner_id) = $2 AND delays = $4
			AND done_at IS NULL AND deleted_at IS NULL`, id, holderID, to, delays)
}

type GetTodoToAssignRow struct {
	GivenBy *uuid.UUID `db:"given_by"`
}

func GetTodoToAssign(ctx context.Context, q sqlx.ExtContext, holderID, id uuid.UUID) (*GetTodoToAssignRow, error) {
	return getHeld[GetTodoToAssignRow](ctx, q, `SELECT given_by FROM todos`, holderID, id)
}

func AssignTodo(ctx context.Context, q sqlx.ExtContext, holderID, id, to uuid.UUID, givenBy *uuid.UUID) error {
	return changeOne(ctx, q, `
		UPDATE todos SET assignee_id = $3, given_by = $2, delays = 0, updated_at = now()
		WHERE id = $1 AND coalesce(assignee_id, owner_id) = $2 AND given_by IS NOT DISTINCT FROM $4
			AND done_at IS NULL AND deleted_at IS NULL`, id, holderID, to, givenBy)
}

type GetTodoToCompleteRow struct {
	CreatedAt time.Time `db:"created_at"`
}

func GetTodoToComplete(ctx context.Context, q sqlx.ExtContext, holderID, id uuid.UUID) (*GetTodoToCompleteRow, error) {
	return getHeld[GetTodoToCompleteRow](ctx, q, `SELECT created_at FROM todos`, holderID, id)
}

func CompleteTodo(ctx context.Context, q sqlx.ExtContext, holderID, id uuid.UUID, at time.Time) error {
	return changeOne(ctx, q, `
		UPDATE todos SET done_at = $3, updated_at = now()
		WHERE id = $1 AND coalesce(assignee_id, owner_id) = $2 AND done_at IS NULL AND deleted_at IS NULL`, id, holderID, at)
}

// Whoever it was assigned to holds a todo, or its owner when nobody was.
func getHeld[T any](ctx context.Context, q sqlx.ExtContext, query string, holderID, id uuid.UUID) (*T, error) {
	var r T
	err := sqlx.GetContext(ctx, q, &r, query+`
		WHERE id = $1 AND coalesce(assignee_id, owner_id) = $2 AND done_at IS NULL AND deleted_at IS NULL`, id, holderID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTodoNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func changeOne(ctx context.Context, q sqlx.ExtContext, query string, args ...any) error {
	res, err := q.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrTodoChanged
	}
	return nil
}
