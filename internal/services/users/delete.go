package users

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/services/users/internal/store"
)

type DeleteParams struct{ ID uuid.UUID }

//sumtype:decl
type DeleteError interface {
	error
	deleteError()
}

type DeleteNotFound struct{}

func (*DeleteNotFound) Error() string { return "user not found" }
func (*DeleteNotFound) deleteError()  {}

type DeleteUnexpected struct{ Cause error }

func (e *DeleteUnexpected) Error() string { return e.Cause.Error() }
func (e *DeleteUnexpected) Unwrap() error { return e.Cause }
func (*DeleteUnexpected) deleteError()    {}

// Delete shuts the user out at once. What other services keep for them goes before FinishDelete.
func (s *Service) Delete(ctx context.Context, p *DeleteParams) DeleteError {
	err := store.StartDeletingUser(ctx, s.db, p.ID)
	if errors.Is(err, store.ErrUserNotFound) {
		return &DeleteNotFound{}
	}
	if err != nil {
		return &DeleteUnexpected{fmt.Errorf("delete user: %w", err)}
	}
	return nil
}
