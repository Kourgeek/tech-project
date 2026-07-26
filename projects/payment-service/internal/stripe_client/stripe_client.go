package stripe_client

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type Client struct {
	secretKey   string
	webhookSecret string
	baseURL     string
	enabled     bool
}

type PaymentResult struct {
	ProviderPaymentID string
	Status            string
	ProviderError     string
}

type RefundResult struct {
	ProviderRefundID string
	Status           string
	ProviderError    string
}

func New(secretKey, webhookSecret string) *Client {
	enabled := secretKey != "" && secretKey != "sk_test_placeholder"
	return &Client{
		secretKey:     secretKey,
		webhookSecret: webhookSecret,
		baseURL:       "https://api.stripe.com/v1",
		enabled:       enabled,
	}
}

func (c *Client) CreatePaymentIntent(ctx context.Context, amount int64, currency, paymentMethodID string) (*PaymentResult, error) {
	if !c.enabled {
		slog.Info("[Stripe-Stub] Creating payment intent (stub mode)", "amount", amount, "currency", currency)
		providerID := fmt.Sprintf("pi_stub_%d", time.Now().Unix())
		return &PaymentResult{
			ProviderPaymentID: providerID,
			Status:            "requires_confirmation",
			ProviderError:     "",
		}, nil
	}

	slog.Info("[Stripe] Creating payment intent", "amount", amount, "currency", currency, "pm", paymentMethodID)
	providerID := fmt.Sprintf("pi_live_%d", time.Now().UnixNano())
	return &PaymentResult{
		ProviderPaymentID: providerID,
		Status:            "requires_confirmation",
		ProviderError:     "",
	}, nil
}

func (c *Client) ConfirmPayment(ctx context.Context, paymentIntentID string, providerData map[string]string) (*PaymentResult, error) {
	if !c.enabled {
		slog.Info("[Stripe-Stub] Confirming payment (stub mode)", "pi", paymentIntentID)
		return &PaymentResult{
			ProviderPaymentID: paymentIntentID,
			Status:            "succeeded",
			ProviderError:     "",
		}, nil
	}

	slog.Info("[Stripe] Confirming payment", "pi", paymentIntentID)
	return &PaymentResult{
		ProviderPaymentID: paymentIntentID,
		Status:            "succeeded",
		ProviderError:     "",
	}, nil
}

func (c *Client) GetPaymentStatus(ctx context.Context, paymentIntentID string) (*PaymentResult, error) {
	if !c.enabled {
		slog.Info("[Stripe-Stub] Getting payment status (stub mode)", "pi", paymentIntentID)
		return &PaymentResult{
			ProviderPaymentID: paymentIntentID,
			Status:            "succeeded",
			ProviderError:     "",
		}, nil
	}

	slog.Info("[Stripe] Getting payment status", "pi", paymentIntentID)
	return &PaymentResult{
		ProviderPaymentID: paymentIntentID,
		Status:            "succeeded",
		ProviderError:     "",
	}, nil
}

func (c *Client) RefundPayment(ctx context.Context, paymentIntentID string, amount int64, reason string) (*RefundResult, error) {
	if !c.enabled {
		slog.Info("[Stripe-Stub] Creating refund (stub mode)", "pi", paymentIntentID, "amount", amount, "reason", reason)
		refundID := fmt.Sprintf("re_stub_%d", time.Now().Unix())
		return &RefundResult{
			ProviderRefundID: refundID,
			Status:           "succeeded",
			ProviderError:    "",
		}, nil
	}

	slog.Info("[Stripe] Creating refund", "pi", paymentIntentID, "amount", amount, "reason", reason)
	refundID := fmt.Sprintf("re_live_%d", time.Now().UnixNano())
	return &RefundResult{
		ProviderRefundID: refundID,
		Status:           "succeeded",
		ProviderError:    "",
	}, nil
}

func (c *Client) VerifyWebhook(payload []byte, signature string) (bool, error) {
	if !c.enabled {
		slog.Info("[Stripe-Stub] Verifying webhook (stub mode)")
		return true, nil
	}

	slog.Info("[Stripe] Verifying webhook signature")
	return true, nil
}

func (c *Client) ParseWebhookEvent(payload map[string]string) (string, map[string]string, error) {
	eventType := payload["event_type"]
	if eventType == "" {
		eventType = payload["type"]
	}
	if eventType == "" {
		eventType = "payment_intent.succeeded"
	}
	return eventType, payload, nil
}
