package notification

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"notification-service/internal/email"
	"notification-service/internal/kafka_consumer"
	"notification-service/internal/push"
	"notification-service/internal/sms"
	"notification-service/internal/template"
)

type Service struct {
	repo       Repository
	emailSender *email.Sender
	pushSender  *push.Sender
	smsSender   *sms.Sender
	templateMgr *template.Manager
	kafkaTopics *kafka_consumer.Topics
}

func NewService(
	repo Repository,
	emailSender *email.Sender,
	pushSender *push.Sender,
	smsSender *sms.Sender,
	templateMgr *template.Manager,
	kafkaTopics *kafka_consumer.Topics,
) *Service {
	return &Service{
		repo:        repo,
		emailSender: emailSender,
		pushSender:  pushSender,
		smsSender:   smsSender,
		templateMgr: templateMgr,
		kafkaTopics: kafkaTopics,
	}
}

func (s *Service) SendNotification(ctx context.Context, input *SendNotificationInput) (*NotificationModel, error) {
	slog.Info("SendNotification", "user_id", input.UserID, "type", input.Type, "channel", input.Channel)

	// Resolve template
	tmpl := s.templateMgr.GetTemplate(input.Type)
	if tmpl == nil {
		tmpl = &template.Template{
			Subject: fmt.Sprintf("Notification: %s", input.Type),
			Body:    fmt.Sprintf("You have a new notification: %s", input.Type),
		}
	}

	// Render template with data
	subject, body := s.templateMgr.Render(tmpl, input.Data)

	// Build notification record
	notification := &NotificationModel{
		UserID:    input.UserID,
		Type:      input.Type,
		Channel:   input.Channel,
		Template:  input.Type,
		Title:     subject,
		Body:      body,
		Recipient: input.Data["email"],
		Metadata:  input.Data,
	}

	if err := s.repo.Create(ctx, notification); err != nil {
		slog.Error("Failed to create notification record", "error", err)
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	// Send via specified channel
	var err error
	switch ChannelType(input.Channel) {
	case ChannelEmail:
		err = s.sendEmail(ctx, notification, subject, body)
	case ChannelPush:
		err = s.sendPush(ctx, notification)
	case ChannelSMS:
		err = s.sendSMS(ctx, notification)
	default:
		err = s.sendEmail(ctx, notification, subject, body)
	}

	if err != nil {
		slog.Error("Failed to send notification", "notification_id", notification.ID, "channel", input.Channel, "error", err)
		s.repo.UpdateStatus(ctx, notification.ID, string(NotificationStatusFailed))
		return notification, fmt.Errorf("failed to send notification via %s: %w", input.Channel, err)
	}

	s.repo.UpdateStatus(ctx, notification.ID, string(NotificationStatusSent))
	slog.Info("Notification sent successfully", "notification_id", notification.ID, "channel", input.Channel)
	return notification, nil
}

func (s *Service) GetUserNotifications(ctx context.Context, input *GetUserNotificationsInput) ([]NotificationRecord, int64, error) {
	slog.Info("GetUserNotifications", "user_id", input.UserID, "page", input.Page, "page_size", input.PageSize)

	notifications, total, err := s.repo.GetByUserID(ctx, input.UserID, input.Page, input.PageSize, input.Type)
	if err != nil {
		slog.Error("GetUserNotifications failed", "error", err)
		return nil, 0, fmt.Errorf("failed to get notifications: %w", err)
	}

	return notifications, total, nil
}

func (s *Service) UpdateNotificationPreferences(ctx context.Context, userID string, channel string, enabled bool) error {
	slog.Info("UpdateNotificationPreferences", "user_id", userID, "channel", channel, "enabled", enabled)

	prefs, err := s.repo.GetPreferences(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get preferences: %w", err)
	}

	switch ChannelType(channel) {
	case ChannelEmail:
		prefs.EmailEnabled = enabled
	case ChannelPush:
		prefs.PushEnabled = enabled
	case ChannelSMS:
		prefs.SMSEnabled = enabled
	}

	if err := s.repo.UpdatePreferences(ctx, prefs); err != nil {
		return fmt.Errorf("failed to update preferences: %w", err)
	}

	slog.Info("Notification preferences updated", "user_id", userID, "channel", channel, "enabled", enabled)
	return nil
}

func (s *Service) HandleKafkaEvent(ctx context.Context, event *kafka_consumer.Event) error {
	slog.Info("Handling Kafka event", "topic", event.Topic, "user_id", event.UserID, "type", event.EventType)

	var channel string
	prefs, err := s.repo.GetPreferences(ctx, event.UserID)
	if err == nil {
		if prefs.EmailEnabled {
			channel = string(ChannelEmail)
		} else if prefs.PushEnabled {
			channel = string(ChannelPush)
		}
	}

	if channel == "" {
		slog.Warn("No enabled channels for user, skipping notification", "user_id", event.UserID)
		return nil
	}

	input := &SendNotificationInput{
		UserID: event.UserID,
		Type:   event.EventType,
		Channel: channel,
		Data:   event.Payload,
	}

	_, err = s.SendNotification(ctx, input)
	return err
}

func (s *Service) sendEmail(ctx context.Context, n *NotificationModel, subject, body string) error {
	if s.emailSender == nil {
		slog.Warn("Email sender not configured, skipping email", "notification_id", n.ID)
		return nil
	}

	emailData := n.Metadata
	to := emailData["email"]
	if to == "" {
		to = fmt.Sprintf("%s@marketplace.local", n.UserID)
	}

	return s.emailSender.Send(ctx, to, subject, body)
}

func (s *Service) sendPush(ctx context.Context, n *NotificationModel) error {
	if s.pushSender == nil || !s.pushSender.IsEnabled() {
		slog.Warn("Push notifications disabled, skipping push", "notification_id", n.ID)
		return nil
	}

	return s.pushSender.Send(ctx, n.UserID, n.Title, n.Body)
}

func (s *Service) sendSMS(ctx context.Context, n *NotificationModel) error {
	if s.smsSender == nil || !s.smsSender.IsEnabled() {
		slog.Warn("SMS disabled, skipping SMS", "notification_id", n.ID)
		return nil
	}

	phone := n.Metadata["phone"]
	if phone == "" {
		phone = fmt.Sprintf("+7-900-%s-%s", n.UserID[4:7], n.UserID[7:10])
	}

	return s.smsSender.Send(ctx, phone, n.Body)
}

// ProcessOrderCreated handles order.created Kafka event.
func (s *Service) ProcessOrderCreated(ctx context.Context, event *kafka_consumer.Event) error {
	event.EventType = "order.created"
	event.Payload["order_id"] = event.Payload["order_id"]
	event.Payload["item_count"] = event.Payload["item_count"]
	return s.HandleKafkaEvent(ctx, event)
}

// ProcessOrderStatusChanged handles order.status_changed Kafka event.
func (s *Service) ProcessOrderStatusChanged(ctx context.Context, event *kafka_consumer.Event) error {
	event.EventType = "order.status_changed"
	event.Payload["from_status"] = event.Payload["from_status"]
	event.Payload["to_status"] = event.Payload["to_status"]
	return s.HandleKafkaEvent(ctx, event)
}

// ProcessPaymentCompleted handles payment.completed Kafka event.
func (s *Service) ProcessPaymentCompleted(ctx context.Context, event *kafka_consumer.Event) error {
	event.EventType = "payment.completed"
	event.Payload["payment_id"] = event.Payload["payment_id"]
	event.Payload["amount"] = event.Payload["amount"]
	return s.HandleKafkaEvent(ctx, event)
}

// ProcessPaymentFailed handles payment.failed Kafka event.
func (s *Service) ProcessPaymentFailed(ctx context.Context, event *kafka_consumer.Event) error {
	event.EventType = "payment.failed"
	event.Payload["payment_id"] = event.Payload["payment_id"]
	event.Payload["amount"] = event.Payload["amount"]
	event.Payload["reason"] = event.Payload["reason"]
	return s.HandleKafkaEvent(ctx, event)
}

// ResolveRecipientEmail finds the email address for a user.
func (s *Service) ResolveRecipientEmail(userID string) string {
	return fmt.Sprintf("%s@marketplace.local", userID)
}

// RenderTemplate renders a notification template with given data.
func (s *Service) RenderTemplate(templateName string, data map[string]string) (string, string) {
	tmpl := s.templateMgr.GetTemplate(templateName)
	if tmpl == nil {
		return fmt.Sprintf("Notification: %s", templateName), fmt.Sprintf("You have a new notification.")
	}
	return s.templateMgr.Render(tmpl, data)
}

// GetAvailableChannels returns the list of available notification channels.
func (s *Service) GetAvailableChannels() []string {
	channels := []string{string(ChannelEmail)}
	if s.pushSender != nil && s.pushSender.IsEnabled() {
		channels = append(channels, string(ChannelPush))
	}
	if s.smsSender != nil && s.smsSender.IsEnabled() {
		channels = append(channels, string(ChannelSMS))
	}
	return channels
}

// GetAvailableTemplates returns all supported notification templates.
func (s *Service) GetAvailableTemplates() []*template.Template {
	return s.templateMgr.GetAllTemplates()
}

// GetTemplateByType returns a template by event type.
func (s *Service) GetTemplateByType(eventType string) *template.Template {
	return s.templateMgr.GetTemplate(eventType)
}

// GetTemplateNames returns all template names.
func (s *Service) GetTemplateNames() []string {
	return s.templateMgr.GetTemplateNames()
}

// IsEmailEnabled checks if email notifications are enabled.
func (s *Service) IsEmailEnabled() bool {
	return s.emailSender != nil
}

// IsPushEnabled checks if push notifications are enabled.
func (s *Service) IsPushEnabled() bool {
	return s.pushSender != nil && s.pushSender.IsEnabled()
}

// IsSMSEnabled checks if SMS notifications are enabled.
func (s *Service) IsSMSEnabled() bool {
	return s.smsSender != nil && s.smsSender.IsEnabled()
}

// GetKafkaTopics returns the configured Kafka topics.
func (s *Service) GetKafkaTopics() *kafka_consumer.Topics {
	return s.kafkaTopics
}

// BuildOrderCreatedPayload builds payload for order.created event.
func BuildOrderCreatedPayload(orderID, userID, totalAmount, currency, itemCount string) map[string]string {
	return map[string]string{
		"order_id":    orderID,
		"user_id":     userID,
		"total_amount": totalAmount,
		"currency":    currency,
		"item_count":  itemCount,
	}
}

// BuildOrderStatusChangedPayload builds payload for order.status_changed event.
func BuildOrderStatusChangedPayload(orderID, userID, fromStatus, toStatus string) map[string]string {
	return map[string]string{
		"order_id":    orderID,
		"user_id":     userID,
		"from_status": fromStatus,
		"to_status":   toStatus,
	}
}

// BuildPaymentCompletedPayload builds payload for payment.completed event.
func BuildPaymentCompletedPayload(paymentID, userID, amount string) map[string]string {
	return map[string]string{
		"payment_id": paymentID,
		"user_id":    userID,
		"amount":     amount,
	}
}

// BuildPaymentFailedPayload builds payload for payment.failed event.
func BuildPaymentFailedPayload(paymentID, userID, amount, reason string) map[string]string {
	return map[string]string{
		"payment_id": paymentID,
		"user_id":    userID,
		"amount":     amount,
		"reason":     reason,
	}
}

// ParseNotificationStatus converts string to NotificationStatus.
func ParseNotificationStatus(status string) NotificationStatus {
	switch status {
	case "PENDING":
		return NotificationStatusPending
	case "SENT":
		return NotificationStatusSent
	case "FAILED":
		return NotificationStatusFailed
	case "DELIVERED":
		return NotificationStatusDelivered
	default:
		return NotificationStatusPending
	}
}

// String returns the string representation of NotificationStatus.
func (s NotificationStatus) String() string {
	return string(s)
}

// IsValid checks if the notification status is valid.
func (s NotificationStatus) IsValid() bool {
	switch s {
	case NotificationStatusPending, NotificationStatusSent, NotificationStatusFailed, NotificationStatusDelivered:
		return true
	default:
		return false
	}
}

// IsTerminal checks if the status is a terminal state.
func (s NotificationStatus) IsTerminal() bool {
	return s == NotificationStatusSent || s == NotificationStatusFailed || s == NotificationStatusDelivered
}

// CanTransition checks if a status transition is valid.
func CanTransition(from, to NotificationStatus) bool {
	if from == to {
		return true
	}
	if from == NotificationStatusPending {
		return to == NotificationStatusSent || to == NotificationStatusFailed
	}
	if from == NotificationStatusSent {
		return to == NotificationStatusDelivered
	}
	return false
}

// FormatNotificationSummary returns a human-readable summary of a notification.
func FormatNotificationSummary(n *NotificationModel) string {
	return fmt.Sprintf("Notification(id=%s, user=%s, type=%s, channel=%s, status=%s)",
		n.ID, n.UserID, n.Type, n.Channel, n.Status)
}

// ValidateSendInput validates the SendNotificationInput.
func ValidateSendInput(input *SendNotificationInput) error {
	if input.UserID == "" {
		return fmt.Errorf("user_id is required")
	}
	if input.Type == "" {
		return fmt.Errorf("type is required")
	}
	if input.Channel == "" {
		return fmt.Errorf("channel is required")
	}
	if !strings.Contains(input.Channel, "email") && !strings.Contains(input.Channel, "push") && !strings.Contains(input.Channel, "sms") {
		return fmt.Errorf("invalid channel: %s", input.Channel)
	}
	return nil
}
