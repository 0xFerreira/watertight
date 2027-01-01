package users

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/services/users/internal/store"
)

type GetParams struct{ ID uuid.UUID }

type GetResult struct {
	ID    uuid.UUID
	Name  string
	Email string
}

//sumtype:decl
type GetError interface {
	error
	getError()
}

type GetNotFound struct{}

func (*GetNotFound) Error() string { return "user not found" }
func (*GetNotFound) getError()     {}

type GetUnexpected struct{ Cause error }

func (e *GetUnexpected) Error() string { return e.Cause.Error() }
func (e *GetUnexpected) Unwrap() error { return e.Cause }
func (*GetUnexpected) getError()       {}

func (s *Service) Get(ctx context.Context, p *GetParams) (*GetResult, GetError) {
	row, err := store.GetUser(ctx, s.db, p.ID)
	if errors.Is(err, store.ErrUserNotFound) {
		return nil, &GetNotFound{}
	}
	if err != nil {
		return nil, &GetUnexpected{fmt.Errorf("get user: %w", err)}
	}
	return &GetResult{ID: row.ID, Name: row.Name, Email: row.Email}, nil
}
