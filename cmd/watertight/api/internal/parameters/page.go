package parameters

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"time"
	"uuid"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// Cursor is the last item of a page. Every list goes by created_at, then id. Clients get it as opaque text.
type Cursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

// Page is where a list starts and how much of it to send.
type Page struct {
	Limit  limit   `query:"limit"`
	Cursor *Cursor `query:"cursor"`
}

type limit int

func (l *limit) UnmarshalText(text []byte) error {
	n, err := strconv.Atoi(string(text))
	if err != nil || n < 1 {
		return errors.New("limit must be a positive number")
	}
	*l = limit(n)
	return nil
}

type position struct {
	CreatedAt time.Time `json:"createdAt"`
	ID        uuid.UUID `json:"id"`
}

func (p Cursor) MarshalText() ([]byte, error) {
	raw, err := json.Marshal(position(p))
	return []byte(base64.RawURLEncoding.EncodeToString(raw)), err
}

func (p *Cursor) UnmarshalText(text []byte) error {
	raw, err := base64.RawURLEncoding.DecodeString(string(text))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, (*position)(p)); err != nil {
		return err
	}
	if p.CreatedAt.IsZero() || p.ID == uuid.Nil() {
		return errors.New("cursor without a position")
	}
	return nil
}
