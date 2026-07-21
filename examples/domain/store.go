package domain

import "context"

// UserStore abstracts persistence for users.
type UserStore interface {
	GetByID(ctx context.Context, id int) (*User, error)
	Save(ctx context.Context, u *User) error
}

// MockUserStore is a lightweight test double.
type MockUserStore struct{}

func (m *MockUserStore) GetByID(ctx context.Context, id int) (*User, error) {
	return &User{
		ID:    id,
		Email: "test@example.com",
	}, nil
}

func (m *MockUserStore) Save(ctx context.Context, u *User) error {
	return nil
}
