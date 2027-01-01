package users

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/services/users/internal/store"
)

type RenameParams struct {
	ID   uuid.UUID
	Name string
}

//sumtype:decl
type RenameError interface {
	error
	renameError()
}

type RenameNotFound struct{}

func (*RenameNotFound) Error() string { return "user not found" }
func (*RenameNotFound) renameError()  {}

type RenameUnexpected struct{ Cause error }

func (e *RenameUnexpected) Error() string { return e.Cause.Error() }
func (e *RenameUnexpected) Unwrap() error { return e.Cause }
func (*RenameUnexpected) renameError()    {}

func (s *Service) Rename(ctx context.Context, p *RenameParams) RenameError {
	err := store.RenameUser(ctx, s.db, p.ID, p.Name)
	if errors.Is(err, store.ErrUserNotFound) {
		return &RenameNotFound{}
	}
	if err != nil {
		return &RenameUnexpected{fmt.Errorf("rename user: %w", err)}
	}
	return nil
}
