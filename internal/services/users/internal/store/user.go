package store

import (
	"context"
	"database/sql"
	"errors"
	"uuid"

	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound = errors.New("user row not found")
	ErrEmailTaken   = errors.New("another user row has the email")
)

// Compared when no user has the email: a faster refusal would tell which emails exist.
const nobodysHash = "$2a$10$tm71vykXDCDvenKYS3ECJOH5iFkqj2h5r669UB6yXbkipzAJIdCZS"

func FindUserByPassword(ctx context.Context, q sqlx.ExtContext, email, password string) (uuid.UUID, error) {
	var r struct {
		ID           uuid.UUID `db:"id"`
		PasswordHash string    `db:"password_hash"`
	}
	err := sqlx.GetContext(ctx, q, &r, `
		SELECT id, password_hash
		FROM users WHERE lower(email) = lower($1) AND status = 'active' AND deleted_at IS NULL`, email)
	if errors.Is(err, sql.ErrNoRows) {
		_ = bcrypt.CompareHashAndPassword([]byte(nobodysHash), []byte(password))
		return uuid.Nil(), ErrUserNotFound
	}
	if err != nil {
		return uuid.Nil(), err
	}
	err = bcrypt.CompareHashAndPassword([]byte(r.PasswordHash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return uuid.Nil(), ErrUserNotFound
	}
	if err != nil {
		return uuid.Nil(), err
	}
	return r.ID, nil
}

type InsertUserRow struct {
	ID       uuid.UUID
	Name     string
	Email    string
	Password string
}

func InsertUser(ctx context.Context, q sqlx.ExtContext, r *InsertUserRow) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(r.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return changeOne(ctx, q, ErrEmailTaken, `
		INSERT INTO users (id, name, email, password_hash) VALUES ($1, $2, $3, $4)
		ON CONFLICT (lower(email)) WHERE deleted_at IS NULL DO NOTHING`, r.ID, r.Name, r.Email, string(hash))
}

type GetUserRow struct {
	ID    uuid.UUID `db:"id"`
	Name  string    `db:"name"`
	Email string    `db:"email"`
}

func GetUser(ctx context.Context, q sqlx.ExtContext, id uuid.UUID) (*GetUserRow, error) {
	var r GetUserRow
	err := sqlx.GetContext(ctx, q, &r, `
		SELECT id, name, email FROM users WHERE id = $1 AND status = 'active' AND deleted_at IS NULL`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func RenameUser(ctx context.Context, q sqlx.ExtContext, id uuid.UUID, name string) error {
	return changeOne(ctx, q, ErrUserNotFound, `
		UPDATE users SET name = $2, updated_at = now()
		WHERE id = $1 AND status = 'active' AND deleted_at IS NULL`, id, name)
}

func StartDeletingUser(ctx context.Context, q sqlx.ExtContext, id uuid.UUID) error {
	return changeOne(ctx, q, ErrUserNotFound, `
		UPDATE users SET status = 'deleting', updated_at = now()
		WHERE id = $1 AND status = 'active' AND deleted_at IS NULL`, id)
}

func ListDeletingUsers(ctx context.Context, q sqlx.ExtContext) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := sqlx.SelectContext(ctx, q, &ids, `SELECT id FROM users WHERE status = 'deleting' AND deleted_at IS NULL`)
	return ids, err
}

func FinishDeletingUser(ctx context.Context, q sqlx.ExtContext, id uuid.UUID) error {
	_, err := q.ExecContext(ctx, `
		UPDATE users SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND status = 'deleting' AND deleted_at IS NULL`, id)
	return err
}

func changeOne(ctx context.Context, q sqlx.ExtContext, errNone error, query string, args ...any) error {
	res, err := q.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errNone
	}
	return nil
}
