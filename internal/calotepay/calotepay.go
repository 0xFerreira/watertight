// Package calotepay is a pretend payment gateway: slow, moody, and sometimes it never answers.
package calotepay

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"
	"uuid"
)

const (
	fastest = 200 * time.Millisecond
	slowest = 8 * time.Second
)

var errNoAnswer = errors.New("calotepay: no answer")

type Client struct {
	mu       sync.Mutex
	declined map[uuid.UUID]bool
}

func New() *Client { return &Client{declined: map[uuid.UUID]bool{}} }

type ChargeParams struct {
	Key         uuid.UUID
	AmountCents int
}

//sumtype:decl
type ChargeError interface {
	error
	chargeError()
}

type ChargeDeclined struct{}

func (*ChargeDeclined) Error() string { return "calotepay: declined" }
func (*ChargeDeclined) chargeError()  {}

// ChargeUnexpected does not mean the charge failed: ask again with the same key.
type ChargeUnexpected struct{ Cause error }

func (e *ChargeUnexpected) Error() string { return e.Cause.Error() }
func (e *ChargeUnexpected) Unwrap() error { return e.Cause }
func (*ChargeUnexpected) chargeError()    {}

func (c *Client) Charge(ctx context.Context, p *ChargeParams) ChargeError {
	declined := c.decide(p.Key)
	select {
	case <-ctx.Done():
		return &ChargeUnexpected{ctx.Err()}
	case <-time.After(fastest + rand.N(slowest-fastest)):
	}
	if rand.IntN(10) == 0 {
		return &ChargeUnexpected{errNoAnswer}
	}
	if declined {
		return &ChargeDeclined{}
	}
	return nil
}

func (c *Client) decide(key uuid.UUID) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	declined, seen := c.declined[key]
	if !seen {
		declined = rand.IntN(4) == 0
		c.declined[key] = declined
	}
	return declined
}
