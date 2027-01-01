package workflows

import (
	"context"

	"watertight/internal/services/billing"
	"watertight/internal/services/todos"
)

func (s *Service) chargeTodos(ctx context.Context) error {
	processing, err := s.todos.ListProcessing(ctx)
	if err != nil {
		return err
	}
	return each(processing, func(t todos.ListProcessingResult) error { return s.chargeTodo(ctx, t) })
}

func (s *Service) chargeTodo(ctx context.Context, t todos.ListProcessingResult) error {
	settle := &todos.SettleParams{ChargeID: t.ChargeID}
	chargeErr := s.billing.Charge(ctx, &billing.ChargeParams{ID: t.ChargeID, UserID: t.OwnerID})
	switch chargeErr.(type) {
	case nil:
		settle.Paid = true
	case *billing.ChargeDeclined:
		settle.Paid = false
	case *billing.ChargeUnexpected:
		return chargeErr
	}
	if err := s.todos.Settle(ctx, settle); err != nil {
		return err
	}
	return nil
}
