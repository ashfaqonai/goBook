package domain

import (
	"context"
	"fmt"
	"log/slog"
)

// UserService depends on UserStore via explicit constructor injection.
type UserService struct {
	store UserStore
	log   *slog.Logger
}

func NewUserService(store UserStore, logger *slog.Logger) *UserService {
	return &UserService{
		store: store,
		log:   logger,
	}
}

func (s *UserService) GetByID(ctx context.Context, id int) (*User, error) {
	user, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	s.log.Info("user fetched", "user_id", user.ID)
	return user, nil
}

func (s *UserService) Save(ctx context.Context, user *User) error {
	if err := s.store.Save(ctx, user); err != nil {
		return fmt.Errorf("save user %d: %w", user.ID, err)
	}
	return nil
}
