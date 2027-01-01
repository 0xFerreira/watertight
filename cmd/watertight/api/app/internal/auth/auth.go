package auth

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"watertight/cmd/watertight/api/internal/response"
	"watertight/internal/services/users"
)

const (
	issuer    = "watertight-app"
	accessTTL = 24 * time.Hour
)

type Tokens struct {
	users  *users.Service
	secret []byte
}

func NewTokens(u *users.Service, secret string) *Tokens {
	return &Tokens{users: u, secret: []byte(secret)}
}

func (t *Tokens) Mint(userID uuid.UUID) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(accessTTL)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   userID.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}).SignedString(t.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign token: %w", err)
	}
	return token, expiresAt, nil
}

type callerKey struct{}

func (t *Tokens) Require(c *fiber.Ctx) error {
	token, ok := strings.CutPrefix(c.Get(fiber.HeaderAuthorization), "Bearer ")
	if !ok {
		return response.Unauthorized(c, "AUTH_REQUIRED")
	}
	userID, err := t.parse(token)
	if errors.Is(err, jwt.ErrTokenExpired) {
		return response.Unauthorized(c, "AUTH_TOKEN_EXPIRED")
	}
	if err != nil {
		return response.Unauthorized(c, "AUTH_TOKEN_INVALID")
	}
	// A token outlives its user, so the user is looked up each time.
	_, userErr := t.users.Get(c.UserContext(), &users.GetParams{ID: userID})
	switch userErr.(type) {
	case nil:
		c.Locals(callerKey{}, userID)
		return c.Next()
	case *users.GetNotFound:
		return response.Unauthorized(c, "AUTH_SESSION_INVALID")
	case *users.GetUnexpected:
		return response.InternalError(c, userErr)
	}
	panic("unreachable")
}

func (t *Tokens) parse(token string) (uuid.UUID, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithIssuer(issuer), jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}), jwt.WithExpirationRequired())
	if err != nil {
		return uuid.Nil(), err
	}
	return uuid.Parse(claims.Subject)
}

func Caller(c *fiber.Ctx) uuid.UUID { return c.Locals(callerKey{}).(uuid.UUID) }
