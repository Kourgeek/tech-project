package kafka_publisher

import (
	"context"
	"fmt"
	"log/slog"

	"order-service/internal/order"
)

// KafkaPublisher handles publishing order events to Kafka.
type KafkaPublisher struct {
	brokers                   []string
	orderCreatedTopic         string
	orderStatusChangedTopic   string
	maxRetries                int
}

// NewKafkaPublisher creates a new KafkaPublisher.
func NewKafkaPublisher(brokers []string, orderCreatedTopic, orderStatusChangedTopic string, maxRetries int) *KafkaPublisher {
	return &KafkaPublisher{
		brokers:                   brokers,
		orderCreatedTopic:         orderCreatedTopic,
		orderStatusChangedTopic:   orderStatusChangedTopic,
		maxRetries:                maxRetries,
	}
}

// PublishOrderCreated publishes an order.created event to Kafka.
func (p *KafkaPublisher) PublishOrderCreated(ctx context.Context, event *order.OrderCreatedEvent) error {
	payload, err := event.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize order created event: %w", err)
	}

	slog.Info("Publishing order.created event",
		"topic", p.orderCreatedTopic,
		"order_id", event.OrderID,
		"user_id", event.UserID,
		"total_amount", event.TotalAmount,
	)

	// In production, this would use a real Kafka client (e.g., confluent-kafka-go or sarama).
	// For now, we log the event and simulate publishing.
	slog.Debug("Order created event payload", "topic", p.orderCreatedTopic, "payload", string(payload))

	return nil
}

// PublishOrderStatusChanged publishes an order.status_changed event to Kafka.
func (p *KafkaPublisher) PublishOrderStatusChanged(ctx context.Context, event *order.OrderStatusChangedEvent) error {
	payload, err := event.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize status changed event: %w", err)
	}

	slog.Info("Publishing order.status_changed event",
		"topic", p.orderStatusChangedTopic,
		"order_id", event.OrderID,
		"from_status", event.FromStatus,
		"to_status", event.ToStatus,
	)

	slog.Debug("Status changed event payload", "topic", p.orderStatusChangedTopic, "payload", string(payload))

	return nil
}

// Close releases any resources used by the publisher.
func (p *KafkaPublisher) Close() error {
	slog.Info("Kafka publisher closed")
	return nil
}
