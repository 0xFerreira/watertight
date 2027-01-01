// Package workflows moves forward what no service can finish alone. It has no tables: what is unfinished is a status on
// the service's own row, so a step that fails or dies is found again on the next run.
package workflows

import (
	"context"
	"errors"
	"sync"

	"watertight/internal/services/billing"
	"watertight/internal/services/todos"
	"watertight/internal/services/users"
)

type Service struct {
	todos   *todos.Service
	users   *users.Service
	billing *billing.Service
}

func New(t *todos.Service, u *users.Service, b *billing.Service) *Service {
	return &Service{todos: t, users: u, billing: b}
}

// Advance moves all unfinished work one step. Runs may overlap: every step can be repeated.
func (s *Service) Advance(ctx context.Context) error {
	var chargeErr, deleteErr error
	var running sync.WaitGroup
	running.Go(func() { chargeErr = s.chargeTodos(ctx) })
	running.Go(func() { deleteErr = s.deleteUsers(ctx) })
	running.Wait()
	return errors.Join(chargeErr, deleteErr)
}

func each[T any](items []T, do func(T) error) error {
	errs := make([]error, len(items))
	var running sync.WaitGroup
	for i, item := range items {
		running.Go(func() { errs[i] = do(item) })
	}
	running.Wait()
	return errors.Join(errs...)
}
