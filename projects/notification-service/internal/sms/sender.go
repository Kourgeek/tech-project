package sms

import (
	"context"
	"log/slog"
)

// Sender handles SMS notification delivery.
// For MVP, this is a stub implementation.
// In production, integrate with Twilio or similar provider.
type Sender struct {
	enabled    bool
	provider   string
	accountSID string
	fromNumber string
}

// NewSender creates a new SMS sender.
func NewSender(provider, accountSID, fromNumber string, enabled bool) *Sender {
	slog.Info("SMS sender configured",
		"provider", provider,
		"enabled", enabled,
	)
	return &Sender{
		enabled:    enabled,
		provider:   provider,
		accountSID: accountSID,
		fromNumber: fromNumber,
	}
}

// NewStubSender creates a stub SMS sender for development/testing.
func NewStubSender() *Sender {
	return &Sender{
		enabled:    false,
		provider:   "stub",
		accountSID: "",
		fromNumber: "",
	}
}

// Send sends an SMS to the specified phone number.
func (s *Sender) Send(ctx context.Context, phone, body string) error {
	if !s.enabled {
		slog.Warn("SMS disabled, stubbing",
			"phone", phone,
			"body", body,
		)
		return nil
	}

	slog.Info("SMS sent (stub)",
		"phone", phone,
		"body", body,
	)
	return nil
}

// IsEnabled returns whether SMS notifications are enabled.
func (s *Sender) IsEnabled() bool {
	return s.enabled
}

// GetProvider returns the SMS provider name.
func (s *Sender) GetProvider() string {
	return s.provider
}

// GetFromNumber returns the configured sender phone number.
func (s *Sender) GetFromNumber() string {
	return s.fromNumber
}
