package app

import (
	"time"

	"github.com/gofiber/fiber/v2"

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
