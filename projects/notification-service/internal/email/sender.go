package email

import (
	"context"
	"fmt"
	"log/slog"

	"gopkg.in/gomail.v2"
)

// Sender handles email notification delivery via SMTP.
type Sender struct {
	dialer   *gomail.Dialer
	fromEmail string
	enabled  bool
}

// NewSender creates a new email sender.
func NewSender(host string, port int, username, password, fromEmail string, enableTLS bool) *Sender {
	dialer := gomail.NewDialer(host, port, username, password)
	dialer.TLSConfig = nil
	if enableTLS {
		dialer.TLSConfig = &struct{}{}
	}

	slog.Info("Email sender configured",
		"host", host,
		"port", port,
		"from", fromEmail,
		"tls", enableTLS,
	)

	return &Sender{
		dialer:    dialer,
		fromEmail: fromEmail,
		enabled:   true,
	}
}

// NewStubSender creates a stub email sender for development/testing.
func NewStubSender() *Sender {
	return &Sender{
		enabled: false,
	}
}

// Send sends an email to the specified recipient.
func (s *Sender) Send(ctx context.Context, to, subject, body string) error {
	if !s.enabled {
		slog.Warn("Email sender not enabled, stubbing", "to", to, "subject", subject)
		return nil
	}

	msg := gomail.NewMessage()
	msg.SetHeader("From", s.fromEmail)
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/plain", body)

	if err := s.dialer.DialAndSend(msg); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	slog.Info("Email sent successfully", "to", to, "subject", subject)
	return nil
}

// IsEnabled returns whether the email sender is enabled.
func (s *Sender) IsEnabled() bool {
	return s.enabled
}

// GetFromEmail returns the configured from email address.
func (s *Sender) GetFromEmail() string {
	return s.fromEmail
}
