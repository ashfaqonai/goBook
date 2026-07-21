package repository

import (
	"context"
	"sync"
	"time"

	"myapp/internal/models"
)

type Database struct {
	DSN string
}

func NewDatabase(dsn string) *Database {
	return &Database{DSN: dsn}
}

type UserStore interface {
	GetByID(ctx context.Context, id int) (*models.User, error)
	Save(ctx context.Context, u *models.User) error
}

type PostgresUserRepository struct {
	db    *Database
	mu    sync.RWMutex
	users map[int]*models.User
}

func NewPostgresUserRepository(db *Database) *PostgresUserRepository {
	return &PostgresUserRepository{
		db: db,
		users: map[int]*models.User{
			1: {
				ID:        1,
				Email:     "alice@example.com",
				CreatedAt: time.Now().UTC(),
				IsActive:  true,
			},
		},
	}
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	_ = ctx
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.users[id]
	if !ok {
		return nil, errNotFound
	}
	cp := *u
	return &cp, nil
}

func (r *PostgresUserRepository) Save(ctx context.Context, u *models.User) error {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *u
	r.users[u.ID] = &cp
	return nil
}

type notFoundError struct{}

func (notFoundError) Error() string { return "user not found" }

var errNotFound = notFoundError{}
