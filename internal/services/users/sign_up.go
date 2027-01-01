package users

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/services/users/internal/rules"
	"watertight/internal/services/users/internal/store"
)

type SignUpParams struct {
	Name     string
	Email    string
	Password string
}

type SignUpResult struct{ UserID uuid.UUID }

//sumtype:decl
type SignUpError interface {
	error
	signUpError()
}

type SignUpEmailTaken struct{}

func (*SignUpEmailTaken) Error() string { return "email already has a user" }
func (*SignUpEmailTaken) signUpError()  {}

type SignUpBadPassword struct{}

func (*SignUpBadPassword) Error() string { return "password too short or too long" }
func (*SignUpBadPassword) signUpError()  {}

type SignUpUnexpected struct{ Cause error }

func (e *SignUpUnexpected) Error() string { return e.Cause.Error() }
func (e *SignUpUnexpected) Unwrap() error { return e.Cause }
func (*SignUpUnexpected) signUpError()    {}

func (s *Service) SignUp(ctx context.Context, p *SignUpParams) (*SignUpResult, SignUpError) {
	if !rules.IsPassword(p.Password) {
		return nil, &SignUpBadPassword{}
	}
	row := &store.InsertUserRow{ID: uuid.NewV7(), Name: p.Name, Email: p.Email, Password: p.Password}
	err := store.InsertUser(ctx, s.db, row)
	if errors.Is(err, store.ErrEmailTaken) {
		return nil, &SignUpEmailTaken{}
	}
	if err != nil {
		return nil, &SignUpUnexpected{fmt.Errorf("sign up: %w", err)}
	}
	return &SignUpResult{UserID: row.ID}, nil
}
