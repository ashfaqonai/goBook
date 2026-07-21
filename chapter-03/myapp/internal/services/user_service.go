package services

import (
	"context"
	"fmt"
	"log/slog"

	"myapp/internal/models"
	"myapp/internal/repository"
)

type UserService struct {
	store repository.UserStore
	log   *slog.Logger
}

func NewUserService(store repository.UserStore, logger *slog.Logger) *UserService {
	return &UserService{
		store: store,
		log:   logger,
	}
}

func (s *UserService) GetByID(ctx context.Context, id int) (*models.User, error) {
	user, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}
