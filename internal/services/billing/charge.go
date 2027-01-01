package billing

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/calotepay"
	"watertight/internal/services/billing/internal/store"
)

const todoPriceCents = 100

type ChargeParams struct {
	ID     uuid.UUID
	UserID uuid.UUID
}

//sumtype:decl
type ChargeError interface {
	error
	chargeError()
}

type ChargeDeclined struct{}

func (*ChargeDeclined) Error() string { return "charge declined" }
func (*ChargeDeclined) chargeError()  {}

type ChargeUnexpected struct{ Cause error }

func (e *ChargeUnexpected) Error() string { return e.Cause.Error() }
func (e *ChargeUnexpected) Unwrap() error { return e.Cause }
func (*ChargeUnexpected) chargeError()    {}

// Charge can run twice: the same id is charged once and always gets the same answer.
// After ChargeUnexpected nobody knows whether it was paid, so ask again with the same id.
func (s *Service) Charge(ctx context.Context, p *ChargeParams) ChargeError {
	row, err := store.GetCharge(ctx, s.db, p.ID)
	if err == nil {
		return answer(row.Status)
	}
	if !errors.Is(err, store.ErrChargeNotFound) {
		return &ChargeUnexpected{fmt.Errorf("charge: %w", err)}
	}

	var status store.ChargeStatus
	payErr := s.gateway.Charge(ctx, &calotepay.ChargeParams{Key: p.ID, AmountCents: todoPriceCents})
	switch payErr.(type) {
	case nil:
		status = store.ChargePaid
	case *calotepay.ChargeDeclined:
		status = store.ChargeDeclined
	case *calotepay.ChargeUnexpected:
		return &ChargeUnexpected{fmt.Errorf("charge: %w", payErr)}
	}
	err = store.InsertCharge(ctx, s.db, &store.InsertChargeRow{ID: p.ID, UserID: p.UserID, AmountCents: todoPriceCents, Status: status})
	if err != nil {
		return &ChargeUnexpected{fmt.Errorf("save charge: %w", err)}
	}
	return answer(status)
}

func answer(s store.ChargeStatus) ChargeError {
	switch s {
	case store.ChargePaid:
		return nil
	case store.ChargeDeclined:
		return &ChargeDeclined{}
	}
	panic("unknown charge status " + string(s))
}
