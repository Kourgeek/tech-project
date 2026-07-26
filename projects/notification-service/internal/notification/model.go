package notification

import (
	"time"
)

type NotificationType string

const (
	NotificationTypeOrderCreated       NotificationType = "order.created"
	NotificationTypeOrderStatusChanged NotificationType = "order.status_changed"
	NotificationTypePaymentCompleted   NotificationType = "payment.completed"
	NotificationTypePaymentFailed      NotificationType = "payment.failed"
)

type ChannelType string

const (
	ChannelEmail ChannelType = "email"
	ChannelPush  ChannelType = "push"
	ChannelSMS   ChannelType = "sms"
)

type NotificationStatus string

const (
	NotificationStatusPending   NotificationStatus = "PENDING"
	NotificationStatusSent      NotificationStatus = "SENT"
	NotificationStatusFailed    NotificationStatus = "FAILED"
	NotificationStatusDelivered NotificationStatus = "DELIVERED"
)

type NotificationModel struct {
	ID         string
	UserID     string
	Type       string
	Channel    string
	Template   string
	Title      string
	Body       string
	Recipient  string
	Status     string
	Metadata   map[string]string
	CreatedAt  time.Time
	DeliveredAt *time.Time
}

type NotificationPreferences struct {
	UserID       string
	EmailEnabled bool
	PushEnabled  bool
	SMSEnabled   bool
	UpdatedAt    time.Time
}

type SendNotificationInput struct {
	UserID   string
	Type     string
	Channel  string
	Template string
	Data     map[string]string
}

type GetUserNotificationsInput struct {
	UserID    string
	Page      int
	PageSize  int
	Type      string
}

type NotificationRecord struct {
	ID           string
	UserID       string
	Type         string
	Channel      string
	Template     string
	Title        string
	Body         string
	Recipient    string
	Status       string
	Metadata     map[string]string
	CreatedAt    int64
	DeliveredAt  int64
}
