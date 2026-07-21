package domain_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"testing"

	"chapter03/examples/domain"
)

func TestMockUserStoreAndService(t *testing.T) {
	store := &domain.MockUserStore{}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	svc := domain.NewUserService(store, logger)

	user, err := svc.GetByID(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "test@example.com" {
		t.Fatalf("email=%q", user.Email)
	}

	if err := svc.Save(context.Background(), user); err != nil {
		t.Fatal(err)
	}
}

func TestNotifierImplementations(t *testing.T) {
	logger := slog.Default()
	var n domain.Notifier = domain.NewSMTPNotifier(logger)
	if err := n.Notify(context.Background(), "a@b.com", "hi"); err != nil {
		t.Fatal(err)
	}
	n = domain.NewTwilioSMSNotifier(logger)
	if err := n.Notify(context.Background(), "+15551212", "hi"); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkSerializeUser(b *testing.B) {
	user := domain.User{
		ID:    1,
		Email: "alice@example.com",
	}

	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(user)
	}
}
