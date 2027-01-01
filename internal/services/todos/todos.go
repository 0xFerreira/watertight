package todos

import (
	"time"

	"github.com/jmoiron/sqlx"
)

type Service struct {
	db  *sqlx.DB
	now func() time.Time
}

func New(db *sqlx.DB, now func() time.Time) *Service { return &Service{db: db, now: now} }
