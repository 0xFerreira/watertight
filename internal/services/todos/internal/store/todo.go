package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"uuid"

	"github.com/jmoiron/sqlx"
)

type TodoStatus string

const (
	TodoProcessing TodoStatus = "processing"
	TodoActive     TodoStatus = "active"
	TodoRefused    TodoStatus = "refused"
)

var (
	ErrTodoNotFound = errors.New("todo row not found")
	ErrTodoExists   = errors.New("another todo row has the id")
	ErrTodoChanged  = errors.New("todo row changed since it was read")
)

type GetTodoRow struct {
	ID         uuid.UUID  `db:"id"`
	AssigneeID *uuid.UUID `db:"assignee_id"`
	Title      string     `db:"title"`
	Status     TodoStatus `db:"status"`
	DueAt      *time.Time `db:"due_at"`
	DoneAt     *time.Time `db:"done_at"`
}

func GetTodo(ctx context.Context, q sqlx.ExtContext, readerID, id uuid.UUID) (*GetTodoRow, error) {
	var r GetTodoRow
	err := sqlx.GetContext(ctx, q, &r, `
		SELECT id, assignee_id, title, status, due_at, done_at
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
	ChargeID  uuid.UUID
	CreatedAt time.Time
}

// InsertTodo fails with ErrTodoExists when the id is taken.
func InsertTodo(ctx context.Context, q sqlx.ExtContext, r *InsertTodoRow) error {
	err := changeOne(ctx, q, `
		INSERT INTO todos (id, owner_id, title, status, charge_id, created_at, updated_at)
		VALUES ($1, $2, $3, 'processing', $4, $5, $5)
		ON CONFLICT (id) DO NOTHING`, r.ID, r.OwnerID, r.Title, r.ChargeID, r.CreatedAt)
	if errors.Is(err, ErrTodoChanged) {
		return ErrTodoExists
	}
	return err
}

type GetCreatedTodoRow struct {
	Status TodoStatus `db:"status"`
}

func GetCreatedTodo(ctx context.Context, q sqlx.ExtContext, ownerID, id uuid.UUID) (*GetCreatedTodoRow, error) {
	return getOwned[GetCreatedTodoRow](ctx, q, `SELECT status FROM todos`, ownerID, id)
}

type ListTodosFilter struct {
	ReaderID uuid.UUID
	Status   *TodoStatus
	Done     *bool
	After    *ListTodosCursor
	Limit    int
}

type ListTodosCursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

type ListTodosRow struct {
	ID         uuid.UUID  `db:"id"`
	AssigneeID *uuid.UUID `db:"assignee_id"`
	Title      string     `db:"title"`
	Status     TodoStatus `db:"status"`
	DueAt      *time.Time `db:"due_at"`
	DoneAt     *time.Time `db:"done_at"`
	CreatedAt  time.Time  `db:"created_at"`
}

// ListTodos goes from the newest down.
func ListTodos(ctx context.Context, q sqlx.ExtContext, f *ListTodosFilter) ([]ListTodosRow, error) {
	var createdAt *time.Time
	var id *uuid.UUID
	if f.After != nil {
		createdAt, id = &f.After.CreatedAt, &f.After.ID
	}
	var rows []ListTodosRow
	err := sqlx.SelectContext(ctx, q, &rows, `
		SELECT id, assignee_id, title, status, due_at, done_at, created_at
		FROM todos
		WHERE (owner_id = $1 OR assignee_id = $1) AND deleted_at IS NULL
			AND ($2::text IS NULL OR status = $2)
			AND ($3::bool IS NULL OR (done_at IS NOT NULL) = $3)
			AND ($4::timestamptz IS NULL OR (created_at, id) < ($4, $5::uuid))
		ORDER BY created_at DESC, id DESC LIMIT $6`, f.ReaderID, f.Status, f.Done, createdAt, id, f.Limit)
	return rows, err
}

type GetTodoToEditRow struct {
	Open bool `db:"open"`
}

func GetTodoToEdit(ctx context.Context, q sqlx.ExtContext, ownerID, id uuid.UUID) (*GetTodoToEditRow, error) {
	return getOwned[GetTodoToEditRow](ctx, q, `SELECT `+open+` FROM todos`, ownerID, id)
}

func EditTodo(ctx context.Context, q sqlx.ExtContext, ownerID, id uuid.UUID, title string) error {
	return changeOne(ctx, q, `
		UPDATE todos SET title = $3, updated_at = now()
		WHERE id = $1 AND owner_id = $2 AND status = 'active' AND done_at IS NULL AND deleted_at IS NULL`, id, ownerID, title)
}

type GetTodoToDeleteRow struct {
	Status TodoStatus `db:"status"`
}

func GetTodoToDelete(ctx context.Context, q sqlx.ExtContext, ownerID, id uuid.UUID) (*GetTodoToDeleteRow, error) {
	return getOwned[GetTodoToDeleteRow](ctx, q, `SELECT status FROM todos`, ownerID, id)
}

func DeleteTodo(ctx context.Context, q sqlx.ExtContext, ownerID, id uuid.UUID) error {
	return changeOne(ctx, q, `
		UPDATE todos SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND owner_id = $2 AND status <> 'processing' AND deleted_at IS NULL`, id, ownerID)
}

type GetTodoToRetryRow struct {
	Status TodoStatus `db:"status"`
}

func GetTodoToRetry(ctx context.Context, q sqlx.ExtContext, ownerID, id uuid.UUID) (*GetTodoToRetryRow, error) {
	return getOwned[GetTodoToRetryRow](ctx, q, `SELECT status FROM todos`, ownerID, id)
}

func RetryTodo(ctx context.Context, q sqlx.ExtContext, ownerID, id, chargeID uuid.UUID) error {
	return changeOne(ctx, q, `
		UPDATE todos SET status = 'processing', charge_id = $3, updated_at = now()
		WHERE id = $1 AND owner_id = $2 AND status = 'refused' AND deleted_at IS NULL`, id, ownerID, chargeID)
}

type ListProcessingTodosRow struct {
	OwnerID  uuid.UUID `db:"owner_id"`
	ChargeID uuid.UUID `db:"charge_id"`
}

func ListProcessingTodos(ctx context.Context, q sqlx.ExtContext) ([]ListProcessingTodosRow, error) {
	var rows []ListProcessingTodosRow
	err := sqlx.SelectContext(ctx, q, &rows, `
		SELECT owner_id, charge_id FROM todos WHERE status = 'processing' AND deleted_at IS NULL`)
	return rows, err
}

// SettleTodo changes nothing when the charge is already settled or belongs to an older try.
func SettleTodo(ctx context.Context, q sqlx.ExtContext, chargeID uuid.UUID, status TodoStatus) error {
	_, err := q.ExecContext(ctx, `
		UPDATE todos SET status = $2, updated_at = now()
		WHERE charge_id = $1 AND status = 'processing'`, chargeID, status)
	return err
}

// DropUserTodos deletes what the user owns and hands back to its owner what they were holding.
func DropUserTodos(ctx context.Context, q sqlx.ExtContext, userID uuid.UUID) error {
	_, err := q.ExecContext(ctx, `
		UPDATE todos SET
			deleted_at  = CASE WHEN owner_id = $1 THEN now() END,
			assignee_id = CASE WHEN owner_id = $1 THEN assignee_id END,
			given_by    = CASE WHEN owner_id = $1 THEN given_by END,
			updated_at  = now()
		WHERE (owner_id = $1 OR assignee_id = $1) AND deleted_at IS NULL`, userID)
	return err
}

type GetTodoToPostponeRow struct {
	Open   bool `db:"open"`
	Delays int  `db:"delays"`
}

func GetTodoToPostpone(ctx context.Context, q sqlx.ExtContext, holderID, id uuid.UUID) (*GetTodoToPostponeRow, error) {
	return getHeld[GetTodoToPostponeRow](ctx, q, `SELECT delays, `+open+` FROM todos`, holderID, id)
}

func PostponeTodo(ctx context.Context, q sqlx.ExtContext, holderID, id uuid.UUID, to time.Time, delays int) error {
	return changeOne(ctx, q, `
		UPDATE todos SET due_at = $3, delays = delays + 1, updated_at = now()
		WHERE id = $1 AND coalesce(assignee_id, owner_id) = $2 AND delays = $4
			AND status = 'active' AND done_at IS NULL AND deleted_at IS NULL`, id, holderID, to, delays)
}

type GetTodoToAssignRow struct {
	Open    bool       `db:"open"`
	GivenBy *uuid.UUID `db:"given_by"`
}

func GetTodoToAssign(ctx context.Context, q sqlx.ExtContext, holderID, id uuid.UUID) (*GetTodoToAssignRow, error) {
	return getHeld[GetTodoToAssignRow](ctx, q, `SELECT given_by, `+open+` FROM todos`, holderID, id)
}

func AssignTodo(ctx context.Context, q sqlx.ExtContext, holderID, id, to uuid.UUID, givenBy *uuid.UUID) error {
	return changeOne(ctx, q, `
		UPDATE todos SET assignee_id = $3, given_by = $2, delays = 0, updated_at = now()
		WHERE id = $1 AND coalesce(assignee_id, owner_id) = $2 AND given_by IS NOT DISTINCT FROM $4
			AND status = 'active' AND done_at IS NULL AND deleted_at IS NULL`, id, holderID, to, givenBy)
}

type GetTodoToCompleteRow struct {
	Open      bool      `db:"open"`
	CreatedAt time.Time `db:"created_at"`
}

func GetTodoToComplete(ctx context.Context, q sqlx.ExtContext, holderID, id uuid.UUID) (*GetTodoToCompleteRow, error) {
	return getHeld[GetTodoToCompleteRow](ctx, q, `SELECT created_at, `+open+` FROM todos`, holderID, id)
}

func CompleteTodo(ctx context.Context, q sqlx.ExtContext, holderID, id uuid.UUID, at time.Time) error {
	return changeOne(ctx, q, `
		UPDATE todos SET done_at = $3, updated_at = now()
		WHERE id = $1 AND coalesce(assignee_id, owner_id) = $2 AND status = 'active' AND done_at IS NULL AND deleted_at IS NULL`, id, holderID, at)
}

// A todo can be worked on once it is paid and until it is done.
const open = `(status = 'active' AND done_at IS NULL) AS open`

// Whoever it was assigned to holds a todo, or its owner when nobody was.
func getHeld[T any](ctx context.Context, q sqlx.ExtContext, query string, holderID, id uuid.UUID) (*T, error) {
	return getOne[T](ctx, q, query+`
		WHERE id = $1 AND coalesce(assignee_id, owner_id) = $2 AND deleted_at IS NULL`, id, holderID)
}

func getOwned[T any](ctx context.Context, q sqlx.ExtContext, query string, ownerID, id uuid.UUID) (*T, error) {
	return getOne[T](ctx, q, query+` WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL`, id, ownerID)
}

func getOne[T any](ctx context.Context, q sqlx.ExtContext, query string, args ...any) (*T, error) {
	var r T
	err := sqlx.GetContext(ctx, q, &r, query, args...)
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
