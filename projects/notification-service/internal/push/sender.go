package push

import (
	"context"
	"log/slog"
)

// Sender handles push notification delivery.
// For MVP, this is a stub implementation.
type Sender struct {
	enabled bool
	provider string
}

// NewSender creates a new push notification sender.
func NewSender(provider string, enabled bool) *Sender {
	slog.Info("Push sender configured",
		"provider", provider,
		"enabled", enabled,
	)
	return &Sender{
		enabled: enabled,
		provider: provider,
	}
}

// NewStubSender creates a stub push notification sender for development/testing.
func NewStubSender() *Sender {
	return &Sender{
		enabled: false,
		provider: "stub",
	}
}

// Send sends a push notification to the specified user.
func (s *Sender) Send(ctx context.Context, userID, title, body string) error {
	if !s.enabled {
		slog.Warn("Push notifications disabled, stubbing",
			"user_id", userID,
			"title", title,
			"body", body,
		)
		return nil
	}

	slog.Info("Push notification sent (stub)",
		"user_id", userID,
		"title", title,
		"body", body,
	)
	return nil
}

// IsEnabled returns whether push notifications are enabled.
func (s *Sender) IsEnabled() bool {
	return s.enabled
}

// GetProvider returns the push notification provider name.
func (s *Sender) GetProvider() string {
	return s.provider
}
