package todos

import (
	"context"
	"fmt"
	"uuid"

	"watertight/internal/services/todos/internal/store"
)

type DropUserParams struct{ UserID uuid.UUID }

//sumtype:decl
type DropUserError interface {
	error
	dropUserError()
}

type DropUserUnexpected struct{ Cause error }

func (e *DropUserUnexpected) Error() string { return e.Cause.Error() }
func (e *DropUserUnexpected) Unwrap() error { return e.Cause }
func (*DropUserUnexpected) dropUserError()  {}

// DropUser deletes the user's todos and returns to their owners the ones they were holding. It can run twice.
func (s *Service) DropUser(ctx context.Context, p *DropUserParams) DropUserError {
	if err := store.DropUserTodos(ctx, s.db, p.UserID); err != nil {
		return &DropUserUnexpected{fmt.Errorf("drop a user's todos: %w", err)}
	}
	return nil
}
