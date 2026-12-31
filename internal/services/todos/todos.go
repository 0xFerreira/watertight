package todos

import "github.com/jmoiron/sqlx"

type Service struct{ db *sqlx.DB }

func New(db *sqlx.DB) *Service { return &Service{db: db} }
