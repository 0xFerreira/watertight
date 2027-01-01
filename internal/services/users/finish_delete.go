package users

import (
	"context"
	"fmt"
	"uuid"

	"watertight/internal/services/users/internal/store"
)

type FinishDeleteParams struct{ ID uuid.UUID }

//sumtype:decl
type FinishDeleteError interface {
	error
	finishDeleteError()
}

type FinishDeleteUnexpected struct{ Cause error }

func (e *FinishDeleteUnexpected) Error() string    { return e.Cause.Error() }
func (e *FinishDeleteUnexpected) Unwrap() error    { return e.Cause }
func (*FinishDeleteUnexpected) finishDeleteError() {}

// FinishDelete can run twice.
func (s *Service) FinishDelete(ctx context.Context, p *FinishDeleteParams) FinishDeleteError {
	if err := store.FinishDeletingUser(ctx, s.db, p.ID); err != nil {
		return &FinishDeleteUnexpected{fmt.Errorf("finish deleting user: %w", err)}
	}
	return nil
}
