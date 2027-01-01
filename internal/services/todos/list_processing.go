package todos

import (
	"context"
	"fmt"
	"uuid"

	"watertight/internal/services/todos/internal/store"
)

type ListProcessingResult struct {
	OwnerID  uuid.UUID
	ChargeID uuid.UUID
}

//sumtype:decl
type ListProcessingError interface {
	error
	listProcessingError()
}

type ListProcessingUnexpected struct{ Cause error }

func (e *ListProcessingUnexpected) Error() string      { return e.Cause.Error() }
func (e *ListProcessingUnexpected) Unwrap() error      { return e.Cause }
func (*ListProcessingUnexpected) listProcessingError() {}

func (s *Service) ListProcessing(ctx context.Context) ([]ListProcessingResult, ListProcessingError) {
	rows, err := store.ListProcessingTodos(ctx, s.db)
	if err != nil {
		return nil, &ListProcessingUnexpected{fmt.Errorf("list processing todos: %w", err)}
	}
	out := make([]ListProcessingResult, len(rows))
	for i, r := range rows {
		out[i] = ListProcessingResult{OwnerID: r.OwnerID, ChargeID: r.ChargeID}
	}
	return out, nil
}
