package kafka

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader   *kafka.Reader
	topic    string
	groupID  string
	handler  MessageHandler
	stopCh   chan struct{}
}

type MessageHandler func(ctx context.Context, msg *kafka.Message) error

func NewConsumer(brokers []string, topic, groupID string, handler MessageHandler) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:        brokers,
			Topic:          topic,
			GroupID:        groupID,
			MinBytes:       10e3,
			MaxBytes:       10e6,
			MaxWait:        250 * time.Millisecond,
			StartOffset:    kafka.LastOffset,
			QueueCapacity:  1000,
		}),
		stopCh: make(chan struct{}),
		handler: handler,
		topic:   topic,
		groupID: groupID,
	}
}

func (c *Consumer) Start(ctx context.Context) error {
	slog.Info("[Kafka] Consumer starting", "brokers", c.reader.Config().Brokers, "topic", c.topic, "group", c.groupID)

	go c.consume(ctx)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		slog.Info("[Kafka] Consumer received shutdown signal")
		close(c.stopCh)
	}()

	return nil
}

func (c *Consumer) consume(ctx context.Context) {
	for {
		select {
		case <-c.stopCh:
			slog.Info("[Kafka] Consumer stopping gracefully")
			return
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				slog.Warn("[Kafka] Failed to read message", "error", err)
				continue
			}

			if err := c.handler(ctx, &msg); err != nil {
				slog.Error("[Kafka] Handler failed for message", "error", err, "offset", msg.Offset)
				continue
			}

			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				slog.Error("[Kafka] Failed to commit message", "error", err)
			}
		}
	}
}

func (c *Consumer) Stop() {
	if err := c.reader.Close(); err != nil {
		slog.Error("[Kafka] Failed to close consumer", "error", err)
	}
}

type OrderConfirmedEvent struct {
	OrderID  string `json:"order_id"`
	UserID   string `json:"user_id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

func ParseOrderConfirmedEvent(data []byte) (*OrderConfirmedEvent, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	payload, ok := raw["payload"].(map[string]interface{})
	if !ok {
		return nil, os.ErrInvalid
	}

	event := &OrderConfirmedEvent{}

	if v, ok := payload["order_id"].(string); ok {
		event.OrderID = v
	}
	if v, ok := payload["user_id"].(string); ok {
		event.UserID = v
	}
	if v, ok := payload["amount"].(float64); ok {
		event.Amount = int64(v)
	}
	if v, ok := payload["currency"].(string); ok {
		event.Currency = v
	}

	return event, nil
}
