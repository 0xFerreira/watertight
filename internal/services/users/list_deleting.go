package users

import (
	"context"
	"fmt"
	"uuid"

	"watertight/internal/services/users/internal/store"
)

type ListDeletingResult struct{ ID uuid.UUID }

//sumtype:decl
type ListDeletingError interface {
	error
	listDeletingError()
}

type ListDeletingUnexpected struct{ Cause error }

func (e *ListDeletingUnexpected) Error() string    { return e.Cause.Error() }
func (e *ListDeletingUnexpected) Unwrap() error    { return e.Cause }
func (*ListDeletingUnexpected) listDeletingError() {}

func (s *Service) ListDeleting(ctx context.Context) ([]ListDeletingResult, ListDeletingError) {
	ids, err := store.ListDeletingUsers(ctx, s.db)
	if err != nil {
		return nil, &ListDeletingUnexpected{fmt.Errorf("list users being deleted: %w", err)}
	}
	out := make([]ListDeletingResult, len(ids))
	for i, id := range ids {
		out[i] = ListDeletingResult{ID: id}
	}
	return out, nil
}
