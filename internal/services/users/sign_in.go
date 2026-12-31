package users

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"watertight/internal/services/users/internal/store"
)

type SignInParams struct {
	Email    string
	Password string
}

type SignInResult struct{ UserID uuid.UUID }

//sumtype:decl
type SignInError interface {
	error
	signInError()
}

type SignInWrongCredentials struct{}

func (*SignInWrongCredentials) Error() string { return "wrong email or password" }
func (*SignInWrongCredentials) signInError()  {}

type SignInUnexpected struct{ Cause error }

func (e *SignInUnexpected) Error() string { return e.Cause.Error() }
func (e *SignInUnexpected) Unwrap() error { return e.Cause }
func (*SignInUnexpected) signInError()    {}

func (s *Service) SignIn(ctx context.Context, p *SignInParams) (*SignInResult, SignInError) {
	userID, err := store.FindUserByPassword(ctx, s.db, p.Email, p.Password)
	if errors.Is(err, store.ErrUserNotFound) {
		return nil, &SignInWrongCredentials{}
	}
	if err != nil {
		return nil, &SignInUnexpected{fmt.Errorf("sign in: %w", err)}
	}
	return &SignInResult{UserID: userID}, nil
}
