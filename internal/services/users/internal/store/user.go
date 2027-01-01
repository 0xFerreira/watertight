package store

import (
	"context"
	"database/sql"
	"errors"
	"uuid"

	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
)

var ErrUserNotFound = errors.New("user row not found")

// Compared when no user has the email: a faster refusal would tell which emails exist.
const nobodysHash = "$2a$10$tm71vykXDCDvenKYS3ECJOH5iFkqj2h5r669UB6yXbkipzAJIdCZS"

func FindUserByPassword(ctx context.Context, q sqlx.ExtContext, email, password string) (uuid.UUID, error) {
	var r struct {
		ID           uuid.UUID `db:"id"`
		PasswordHash string    `db:"password_hash"`
	}
	err := sqlx.GetContext(ctx, q, &r, `
		SELECT id, password_hash
		FROM users WHERE lower(email) = lower($1) AND deleted_at IS NULL`, email)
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

type GetUserRow struct {
	ID   uuid.UUID `db:"id"`
	Name string    `db:"name"`
}

func GetUser(ctx context.Context, q sqlx.ExtContext, id uuid.UUID) (*GetUserRow, error) {
	var r GetUserRow
	err := sqlx.GetContext(ctx, q, &r, `SELECT id, name FROM users WHERE id = $1 AND deleted_at IS NULL`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}
