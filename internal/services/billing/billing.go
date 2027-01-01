package billing

import (
	"github.com/jmoiron/sqlx"

	"watertight/internal/calotepay"
)

type Service struct {
	db      *sqlx.DB
	gateway *calotepay.Client
}

func New(db *sqlx.DB, gateway *calotepay.Client) *Service { return &Service{db: db, gateway: gateway} }
