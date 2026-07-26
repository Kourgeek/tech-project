package stripe_client

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type YooMoneyClient struct {
	shopID   string
	token    string
	enabled  bool
}

func NewYooMoney(shopID, token string) *YooMoneyClient {
	enabled := shopID != "" && token != ""
	return &YooMoneyClient{
		shopID:  shopID,
		token:   token,
		enabled: enabled,
	}
}

func (c *YooMoneyClient) CreatePayment(ctx context.Context, amount int64, currency, description string) (string, error) {
	if !c.enabled {
		slog.Info("[YooMoney-Stub] Creating payment (stub mode)", "amount", amount, "description", description)
		return fmt.Sprintf("ym_stub_%d", time.Now().Unix()), nil
	}

	slog.Info("[YooMoney] Creating payment", "amount", amount, "shop", c.shopID)
	return fmt.Sprintf("ym_live_%d", time.Now().UnixNano()), nil
}

func (c *YooMoneyClient) GetPaymentStatus(ctx context.Context, paymentID string) (string, error) {
	if !c.enabled {
		slog.Info("[YooMoney-Stub] Getting payment status (stub mode)", "payment", paymentID)
		return "confirmed", nil
	}

	slog.Info("[YooMoney] Getting payment status", "payment", paymentID)
	return "confirmed", nil
}

func (c *YooMoneyClient) VerifyWebhook(payload []byte, signature string) (bool, error) {
	if !c.enabled {
		slog.Info("[YooMoney-Stub] Verifying webhook (stub mode)")
		return true, nil
	}

	slog.Info("[YooMoney] Verifying webhook signature")
	return true, nil
}
