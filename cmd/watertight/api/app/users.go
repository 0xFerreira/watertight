package app

import (
	"strings"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v2"

	"watertight/cmd/watertight/api/app/internal/auth"
	"watertight/cmd/watertight/api/internal/response"
	"watertight/internal/services/users"
)

type signInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type signInResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func (s *Surface) signIn(c *fiber.Ctx) error {
	var req signInRequest
	if err := c.BodyParser(&req); err != nil || req.Email == "" || req.Password == "" {
		return response.BadRequest(c, "INVALID_BODY")
	}
	res, signInErr := s.users.SignIn(c.UserContext(), &users.SignInParams{Email: req.Email, Password: req.Password})
	switch signInErr.(type) {
	case nil:
		token, expiresAt, err := s.tokens.Mint(res.UserID)
		if err != nil {
			return response.InternalError(c, err)
		}
		return response.Success(c, &signInResponse{Token: token, ExpiresAt: expiresAt})
	case *users.SignInWrongCredentials:
		return response.Unauthorized(c, "WRONG_CREDENTIALS")
	case *users.SignInUnexpected:
		return response.InternalError(c, signInErr)
	}
	panic("unreachable")
}

type signUpRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type signUpResponse struct {
	ID uuid.UUID `json:"id"`
}

func (s *Surface) signUp(c *fiber.Ctx) error {
	var req signUpRequest
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Name) == "" || !strings.Contains(req.Email, "@") {
		return response.BadRequest(c, "INVALID_BODY")
	}
	res, signUpErr := s.users.SignUp(c.UserContext(), &users.SignUpParams{Name: req.Name, Email: req.Email, Password: req.Password})
	switch signUpErr.(type) {
	case nil:
		return response.Created(c, &signUpResponse{ID: res.UserID})
	case *users.SignUpEmailTaken:
		return response.Conflict(c, "EMAIL_TAKEN")
	case *users.SignUpBadPassword:
		return response.BadRequest(c, "BAD_PASSWORD")
	case *users.SignUpUnexpected:
		return response.InternalError(c, signUpErr)
	}
	panic("unreachable")
}

type getMeResponse struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
}

func (s *Surface) getMe(c *fiber.Ctx) error {
	res, getErr := s.users.Get(c.UserContext(), &users.GetParams{ID: auth.Caller(c)})
	switch getErr.(type) {
	case nil:
		return response.Success(c, &getMeResponse{ID: res.ID, Name: res.Name, Email: res.Email})
	case *users.GetNotFound:
		return response.NotFound(c, "USER_NOT_FOUND")
	case *users.GetUnexpected:
		return response.InternalError(c, getErr)
	}
	panic("unreachable")
}

type renameMeRequest struct {
	Name string `json:"name"`
}

func (s *Surface) renameMe(c *fiber.Ctx) error {
	var req renameMeRequest
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		return response.BadRequest(c, "INVALID_BODY")
	}
	renameErr := s.users.Rename(c.UserContext(), &users.RenameParams{ID: auth.Caller(c), Name: req.Name})
	switch renameErr.(type) {
	case nil:
		return response.Success(c, nil)
	case *users.RenameNotFound:
		return response.NotFound(c, "USER_NOT_FOUND")
	case *users.RenameUnexpected:
		return response.InternalError(c, renameErr)
	}
	panic("unreachable")
}

func (s *Surface) deleteMe(c *fiber.Ctx) error {
	deleteErr := s.users.Delete(c.UserContext(), &users.DeleteParams{ID: auth.Caller(c)})
	switch deleteErr.(type) {
	case nil:
		return response.Success(c, nil)
	case *users.DeleteNotFound:
		return response.NotFound(c, "USER_NOT_FOUND")
	case *users.DeleteUnexpected:
		return response.InternalError(c, deleteErr)
	}
	panic("unreachable")
}
