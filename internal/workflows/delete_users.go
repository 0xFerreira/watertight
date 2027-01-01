package workflows

import (
	"context"

	"watertight/internal/services/todos"
	"watertight/internal/services/users"
)

func (s *Service) deleteUsers(ctx context.Context) error {
	deleting, err := s.users.ListDeleting(ctx)
	if err != nil {
		return err
	}
	return each(deleting, func(u users.ListDeletingResult) error { return s.deleteUser(ctx, u) })
}

func (s *Service) deleteUser(ctx context.Context, u users.ListDeletingResult) error {
	if err := s.todos.DropUser(ctx, &todos.DropUserParams{UserID: u.ID}); err != nil {
		return err
	}
	if err := s.users.FinishDelete(ctx, &users.FinishDeleteParams{ID: u.ID}); err != nil {
		return err
	}
	return nil
}
