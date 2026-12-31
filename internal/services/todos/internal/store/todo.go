package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"uuid"

	"github.com/jmoiron/sqlx"
)

var ErrTodoNotFound = errors.New("todo row not found")

type GetTodoRow struct {
	ID         uuid.UUID  `db:"id"`
	AssigneeID *uuid.UUID `db:"assignee_id"`
	Title      string     `db:"title"`
	DoneAt     *time.Time `db:"done_at"`
}

func GetTodo(ctx context.Context, q sqlx.ExtContext, ownerID, id uuid.UUID) (*GetTodoRow, error) {
	var r GetTodoRow
	err := sqlx.GetContext(ctx, q, &r, `
		SELECT id, assignee_id, title, done_at
		FROM todos WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL`, id, ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTodoNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}
