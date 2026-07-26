package kafka

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
	topic  string
}

func NewProducer(brokers []string, topic string) *Producer {
	return &Producer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        topic,
			Balancer:     &kafka.LeastBytes{},
			BatchSize:    1,
			FlushFrequency: 250 * time.Millisecond,
		},
		topic: topic,
	}
}

func (p *Producer) Start() {
	slog.Info("[Kafka] Producer initialized", "brokers", p.writer.Addr, "topic", p.topic)
}

func (p *Producer) Stop() {
	if err := p.writer.Close(); err != nil {
		slog.Error("[Kafka] Failed to close producer", "error", err)
	}
}

func (p *Producer) Publish(ctx context.Context, eventType string, payload interface{}) error {
	data, err := json.Marshal(map[string]interface{}{
		"event_type": eventType,
		"payload":    payload,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Topic: p.topic,
		Key:   kafka.ByteEncoder([]byte(eventType)),
		Value: data,
	}

	err = p.writer.WriteMessages(ctx, msg)
	if err != nil {
		slog.Error("[Kafka] Failed to publish event", "event", eventType, "error", err)
		return err
	}

	slog.Info("[Kafka] Event published", "event", eventType, "topic", p.topic)
	return nil
}

func (p *Producer) PublishPaymentCreated(ctx context.Context, orderID, userID string, amount int64, currency string) error {
	return p.Publish(ctx, "payment.created", map[string]interface{}{
		"order_id": orderID,
		"user_id":  userID,
		"amount":   amount,
		"currency": currency,
	})
}

func (p *Producer) PublishPaymentCompleted(ctx context.Context, paymentID, orderID, userID string, amount int64, currency string) error {
	return p.Publish(ctx, "payment.completed", map[string]interface{}{
		"payment_id": paymentID,
		"order_id":   orderID,
		"user_id":    userID,
		"amount":     amount,
		"currency":   currency,
	})
}

func (p *Producer) PublishPaymentFailed(ctx context.Context, paymentID, orderID, userID, errorMessage string) error {
	return p.Publish(ctx, "payment.failed", map[string]interface{}{
		"payment_id":   paymentID,
		"order_id":     orderID,
		"user_id":      userID,
		"error_message": errorMessage,
	})
}
