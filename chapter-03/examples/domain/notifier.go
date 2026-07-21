package domain

import (
	"context"
	"log/slog"
)

// Notifier abstracts notification delivery.
type Notifier interface {
	Notify(ctx context.Context, to string, msg string) error
}

// SMTPNotifier satisfies Notifier.
type SMTPNotifier struct {
	log *slog.Logger
}

func NewSMTPNotifier(log *slog.Logger) *SMTPNotifier {
	return &SMTPNotifier{log: log}
}

func (n *SMTPNotifier) Notify(ctx context.Context, to string, msg string) error {
	n.log.Info("smtp notify", "to", to, "msg", msg)
	return nil
}

// TwilioSMSNotifier also satisfies Notifier.
type TwilioSMSNotifier struct {
	log *slog.Logger
}

func NewTwilioSMSNotifier(log *slog.Logger) *TwilioSMSNotifier {
	return &TwilioSMSNotifier{log: log}
}

func (n *TwilioSMSNotifier) Notify(ctx context.Context, to string, msg string) error {
	n.log.Info("sms notify", "to", to, "msg", msg)
	return nil
}

// LogLogin demonstrates structured slog usage from the chapter.
func LogLogin(user User, remoteAddr string) {
	slog.Info(
		"user login",
		"user_id", user.ID,
		"ip", remoteAddr,
	)
}