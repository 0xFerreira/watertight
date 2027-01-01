package store

import (
	"context"
	"database/sql"
	"errors"
	"uuid"

	"github.com/jmoiron/sqlx"
)

type ChargeStatus string

const (
	ChargePaid     ChargeStatus = "paid"
	ChargeDeclined ChargeStatus = "declined"
)

var ErrChargeNotFound = errors.New("charge row not found")

type GetChargeRow struct {
	Status ChargeStatus `db:"status"`
}

func GetCharge(ctx context.Context, q sqlx.ExtContext, id uuid.UUID) (*GetChargeRow, error) {
	var r GetChargeRow
	err := sqlx.GetContext(ctx, q, &r, `SELECT status FROM billing_charges WHERE id = $1 AND deleted_at IS NULL`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrChargeNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

type InsertChargeRow struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	AmountCents int
	Status      ChargeStatus
}

// InsertCharge keeps the first answer when the same charge is saved twice.
func InsertCharge(ctx context.Context, q sqlx.ExtContext, r *InsertChargeRow) error {
	_, err := q.ExecContext(ctx, `
		INSERT INTO billing_charges (id, user_id, amount_cents, status) VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO NOTHING`, r.ID, r.UserID, r.AmountCents, r.Status)
	return err
}
