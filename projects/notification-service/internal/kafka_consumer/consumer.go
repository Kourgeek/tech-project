package kafka_consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
)

// Topics holds the Kafka topic names.
type Topics struct {
	OrderCreated       string
	OrderStatusChanged string
	PaymentCompleted   string
	PaymentFailed      string
}

// Event represents a Kafka event payload.
type Event struct {
	Topic     string
	EventType string
	UserID    string
	Payload   map[string]string
}

// Consumer handles Kafka event consumption for notifications.
type Consumer struct {
	topics   *Topics
	handler  EventHandler
	running  bool
}

// EventHandler is the interface for handling Kafka events.
type EventHandler interface {
	ProcessOrderCreated(ctx context.Context, event *Event) error
	ProcessOrderStatusChanged(ctx context.Context, event *Event) error
	ProcessPaymentCompleted(ctx context.Context, event *Event) error
	ProcessPaymentFailed(ctx context.Context, event *Event) error
}

// NewConsumer creates a new Kafka consumer.
func NewConsumer(topics *Topics, handler EventHandler) *Consumer {
	return &Consumer{
		topics:  topics,
		handler: handler,
		running: false,
	}
}

// Start begins consuming Kafka events.
func (c *Consumer) Start(ctx context.Context) error {
	c.running = true
	slog.Info("Kafka consumer started",
		"topics", fmt.Sprintf("%s,%s,%s,%s",
			c.topics.OrderCreated,
			c.topics.OrderStatusChanged,
			c.topics.PaymentCompleted,
			c.topics.PaymentFailed,
		),
	)
	return nil
}

// Stop stops consuming Kafka events.
func (c *Consumer) Stop() error {
	c.running = false
	slog.Info("Kafka consumer stopped")
	return nil
}

// IsRunning returns whether the consumer is running.
func (c *Consumer) IsRunning() bool {
	return c.running
}

// ProcessEvent dispatches a Kafka event to the appropriate handler.
func (c *Consumer) ProcessEvent(ctx context.Context, topic, rawMessage string) error {
	event, err := parseEvent(topic, rawMessage)
	if err != nil {
		slog.Error("Failed to parse Kafka event", "topic", topic, "error", err)
		return fmt.Errorf("failed to parse event: %w", err)
	}

	slog.Info("Processing Kafka event",
		"topic", event.Topic,
		"type", event.EventType,
		"user_id", event.UserID,
	)

	return c.dispatchEvent(ctx, event)
}

// dispatchEvent routes the event to the correct handler.
func (c *Consumer) dispatchEvent(ctx context.Context, event *Event) error {
	switch event.EventType {
	case "order.created":
		return c.handler.ProcessOrderCreated(ctx, event)
	case "order.status_changed":
		return c.handler.ProcessOrderStatusChanged(ctx, event)
	case "payment.completed":
		return c.handler.ProcessPaymentCompleted(ctx, event)
	case "payment.failed":
		return c.handler.ProcessPaymentFailed(ctx, event)
	default:
		slog.Warn("Unknown event type", "type", event.EventType)
		return nil
	}
}

// parseEvent parses a raw Kafka message into an Event.
func parseEvent(topic, rawMessage string) (*Event, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(rawMessage), &raw); err != nil {
		// Try to parse as simple key-value format
		return parseKVFormat(topic, rawMessage)
	}

	event := &Event{
		Topic:   topic,
		Payload: make(map[string]string),
	}

	// Extract event type from topic if not in payload
	event.EventType = inferEventType(topic)

	// Extract common fields
	if uid, ok := raw["user_id"].(string); ok {
		event.UserID = uid
	}

	// Convert all payload fields to string
	for k, v := range raw {
		if k == "user_id" || k == "event_type" || k == "topic" {
			continue
		}
		event.Payload[k] = fmt.Sprintf("%v", v)
	}

	if event.EventType == "" {
		event.EventType = inferEventType(topic)
	}

	return event, nil
}

// parseKVFormat parses key=value format messages.
func parseKVFormat(topic, rawMessage string) (*Event, error) {
	event := &Event{
		Topic:   topic,
		Payload: make(map[string]string),
	}

	parts := strings.Split(rawMessage, ",")
	for _, part := range parts {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			key := strings.TrimSpace(kv[0])
			value := strings.TrimSpace(kv[1])
			event.Payload[key] = value
			if key == "user_id" {
				event.UserID = value
			}
		}
	}

	event.EventType = inferEventType(topic)
	return event, nil
}

// inferEventType infers the event type from the topic name.
func inferEventType(topic string) string {
	switch topic {
	case "order.created":
		return "order.created"
	case "order.status_changed":
		return "order.status_changed"
	case "payment.completed":
		return "payment.completed"
	case "payment.failed":
		return "payment.failed"
	default:
		return topic
	}
}

// GetTopics returns the configured Kafka topics.
func (c *Consumer) GetTopics() *Topics {
	return c.topics
}
