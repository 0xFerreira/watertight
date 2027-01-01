package todos

import (
	"context"
	"fmt"
	"uuid"

	"watertight/internal/services/todos/internal/store"
)

type SettleParams struct {
	ChargeID uuid.UUID
	Paid     bool
}

//sumtype:decl
type SettleError interface {
	error
	settleError()
}

type SettleUnexpected struct{ Cause error }

func (e *SettleUnexpected) Error() string { return e.Cause.Error() }
func (e *SettleUnexpected) Unwrap() error { return e.Cause }
func (*SettleUnexpected) settleError()    {}

// Settle can run twice for the same charge.
func (s *Service) Settle(ctx context.Context, p *SettleParams) SettleError {
	status := store.TodoRefused
	if p.Paid {
		status = store.TodoActive
	}
	if err := store.SettleTodo(ctx, s.db, p.ChargeID, status); err != nil {
		return &SettleUnexpected{fmt.Errorf("settle todo: %w", err)}
	}
	return nil
}
