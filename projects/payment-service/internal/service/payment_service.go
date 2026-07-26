package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"payment-service/internal/kafka/producer"
	"payment-service/internal/model"
	"payment-service/internal/repository"
	"payment-service/internal/stripe_client"
	paymentv1 "projects/payment-service/proto/gen/payment/v1"
)

type PaymentService struct {
	paymentRepo    *repository.PaymentRepository
	methodRepo     *repository.PaymentMethodRepository
	refundRepo     *repository.RefundRepository
	stripeClient   *stripe_client.Client
	yoomoneyClient *stripe_client.YooMoneyClient
	kafkaProducer  *producer.Producer
}

func NewPaymentService(
	paymentRepo *repository.PaymentRepository,
	methodRepo *repository.PaymentMethodRepository,
	refundRepo *repository.RefundRepository,
	stripeClient *stripe_client.Client,
	yoomoneyClient *stripe_client.YooMoneyClient,
	kafkaProducer *producer.Producer,
) *PaymentService {
	return &PaymentService{
		paymentRepo:    paymentRepo,
		methodRepo:     methodRepo,
		refundRepo:     refundRepo,
		stripeClient:   stripeClient,
		yoomoneyClient: yoomoneyClient,
		kafkaProducer:  kafkaProducer,
	}
}

func (s *PaymentService) CreatePayment(ctx context.Context, req *paymentv1.CreatePaymentRequest) (*paymentv1.Payment, error) {
	slog.Info("[Payment] Creating payment", "order_id", req.OrderId, "user_id", req.UserId, "amount", req.Amount)

	payment := &model.Payment{
		ID:        model.NewID(),
		OrderID:   req.OrderId,
		UserID:    req.UserId,
		Amount:    req.Amount,
		Currency:  req.Currency,
		Status:    string(paymentv1.PaymentStatus_PAYMENT_STATUS_PENDING),
		Provider:  string(paymentv1.PaymentProvider(req.Provider)),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	if req.PaymentMethodId != "" {
		payment.PaymentMethodID = req.PaymentMethodId
	}

	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		slog.Error("[Payment] Failed to create payment in DB", "error", err)
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	if err := s.kafkaProducer.PublishPaymentCreated(ctx, req.OrderId, req.UserId, req.Amount, req.Currency); err != nil {
		slog.Warn("[Payment] Failed to publish payment created event", "error", err)
	}

	payment.Status = string(paymentv1.PaymentStatus_PAYMENT_STATUS_CREATED)
	payment.UpdatedAt = time.Now().UTC()
	s.paymentRepo.Update(ctx, payment)

	slog.Info("[Payment] Payment created", "payment_id", payment.ID, "order_id", payment.OrderID)
	return payment.ToProto(), nil
}

func (s *PaymentService) ConfirmPayment(ctx context.Context, req *paymentv1.ConfirmPaymentRequest) (*paymentv1.Payment, error) {
	slog.Info("[Payment] Confirming payment", "payment_id", req.PaymentId)

	payment, err := s.paymentRepo.GetByID(ctx, req.PaymentId)
	if err != nil {
		slog.Error("[Payment] Payment not found", "payment_id", req.PaymentId, "error", err)
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	if payment.Status == string(paymentv1.PaymentStatus_PAYMENT_STATUS_COMPLETED) {
		return payment.ToProto(), nil
	}

	var providerResult interface {
		GetProviderPaymentID() string
		GetStatus() string
		GetProviderError() string
	}

	switch payment.Provider {
	case string(paymentv1.PaymentProvider_PAYMENT_PROVIDER_STRIPE):
		result, err := s.stripeClient.ConfirmPayment(ctx, payment.ProviderPaymentID, req.ProviderData)
		if err != nil {
			s.handlePaymentFailure(ctx, payment, err.Error())
			return nil, fmt.Errorf("stripe confirm failed: %w", err)
		}
		providerResult = stripeResultAdapter{result}
	case string(paymentv1.PaymentProvider_PAYMENT_PROVIDER_YOOMONEY):
		paymentID, err := s.yoomoneyClient.GetPaymentStatus(ctx, payment.ProviderPaymentID)
		if err != nil {
			s.handlePaymentFailure(ctx, payment, err.Error())
			return nil, fmt.Errorf("yoomoney confirm failed: %w", err)
		}
		providerResult = yoomoneyResultAdapter{paymentID: paymentID, status: "confirmed"}
	default:
		s.handlePaymentFailure(ctx, payment, "unknown provider")
		return nil, fmt.Errorf("unknown payment provider: %s", payment.Provider)
	}

	payment.Status = string(paymentv1.PaymentStatus_PAYMENT_STATUS_COMPLETED)
	payment.ProviderPaymentID = providerResult.GetProviderPaymentID()
	now := time.Now().UTC()
	payment.PaidAt = &now
	payment.UpdatedAt = now

	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		slog.Error("[Payment] Failed to update payment status", "error", err)
		return nil, fmt.Errorf("failed to update payment: %w", err)
	}

	if err := s.kafkaProducer.PublishPaymentCompleted(ctx, payment.ID, payment.OrderID, payment.UserID, payment.Amount, payment.Currency); err != nil {
		slog.Warn("[Payment] Failed to publish payment completed event", "error", err)
	}

	slog.Info("[Payment] Payment confirmed", "payment_id", payment.ID, "order_id", payment.OrderID)
	return payment.ToProto(), nil
}

func (s *PaymentService) GetPayment(ctx context.Context, req *paymentv1.GetPaymentRequest) (*paymentv1.Payment, error) {
	payment, err := s.paymentRepo.GetByID(ctx, req.PaymentId)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}
	return payment.ToProto(), nil
}

func (s *PaymentService) RefundPayment(ctx context.Context, req *paymentv1.RefundPaymentRequest) (*paymentv1.Refund, error) {
	slog.Info("[Payment] Processing refund", "payment_id", req.PaymentId, "amount", req.Amount)

	payment, err := s.paymentRepo.GetByID(ctx, req.PaymentId)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	if payment.Status != string(paymentv1.PaymentStatus_PAYMENT_STATUS_COMPLETED) {
		return nil, fmt.Errorf("can only refund completed payments, current status: %s", payment.Status)
	}

	if req.Amount > payment.Amount {
		return nil, fmt.Errorf("refund amount %d exceeds payment amount %d", req.Amount, payment.Amount)
	}

	refund := &model.Refund{
		ID:        model.NewID(),
		PaymentID: payment.ID,
		UserID:    payment.UserID,
		Amount:    req.Amount,
		Currency:  payment.Currency,
		Status:    "pending",
		Reason:    req.Reason,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.refundRepo.Create(ctx, refund); err != nil {
		return nil, fmt.Errorf("failed to create refund: %w", err)
	}

	var providerRefundID string
	switch payment.Provider {
	case string(paymentv1.PaymentProvider_PAYMENT_PROVIDER_STRIPE):
		result, err := s.stripeClient.RefundPayment(ctx, payment.ProviderPaymentID, req.Amount, req.Reason)
		if err != nil {
			slog.Error("[Payment] Stripe refund failed", "error", err)
			refund.Status = "failed"
			s.refundRepo.Update(ctx, refund)
			return nil, fmt.Errorf("stripe refund failed: %w", err)
		}
		providerRefundID = result.ProviderRefundID
		refund.Status = "succeeded"
		refund.ProviderRefundID = providerRefundID
		refundNow := time.Now().UTC()
		refund.RefundedAt = &refundNow
	case string(paymentv1.PaymentProvider_PAYMENT_PROVIDER_YOOMONEY):
		refundID, err := s.yoomoneyClient.GetPaymentStatus(ctx, payment.ProviderPaymentID)
		if err != nil {
			slog.Error("[Payment] YooMoney refund failed", "error", err)
			refund.Status = "failed"
			s.refundRepo.Update(ctx, refund)
			return nil, fmt.Errorf("yoomoney refund failed: %w", err)
		}
		providerRefundID = refundID
		refund.Status = "succeeded"
		refund.ProviderRefundID = providerRefundID
		refundNow := time.Now().UTC()
		refund.RefundedAt = &refundNow
	default:
		refund.Status = "failed"
		s.refundRepo.Update(ctx, refund)
		return nil, fmt.Errorf("unknown payment provider for refund: %s", payment.Provider)
	}

	if err := s.refundRepo.Update(ctx, refund); err != nil {
		slog.Error("[Payment] Failed to update refund status", "error", err)
	}

	if req.Amount == payment.Amount {
		payment.Status = string(paymentv1.PaymentStatus_PAYMENT_STATUS_REFUNDED)
	} else {
		payment.Status = string(paymentv1.PaymentStatus_PAYMENT_STATUS_PARTIALLY_REFUNDED)
	}
	payment.UpdatedAt = time.Now().UTC()
	s.paymentRepo.Update(ctx, payment)

	slog.Info("[Payment] Refund processed", "refund_id", refund.ID, "payment_id", refund.PaymentID)
	return refund.ToProto(), nil
}

func (s *PaymentService) GetUserPayments(ctx context.Context, req *paymentv1.GetUserPaymentsRequest) (*paymentv1.PaymentList, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var payments []model.Payment
	var total int64
	var err error

	if req.StatusFilter != paymentv1.PaymentStatus_PAYMENT_STATUS_UNSPECIFIED {
		payments, total, err = s.paymentRepo.ListByUserFiltered(ctx, req.UserId, page, int(pageSize), string(req.StatusFilter))
	} else {
		payments, total, err = s.paymentRepo.ListByUser(ctx, req.UserId, page, int(pageSize))
	}

	if err != nil {
		return nil, fmt.Errorf("failed to list payments: %w", err)
	}

	protoPayments := make([]*paymentv1.Payment, len(payments))
	for i, p := range payments {
		protoPayments[i] = p.ToProto()
	}

	return &paymentv1.PaymentList{
		Payments: protoPayments,
		Pagination: &paymentv1.Pagination{
			Page:    int32(page),
			PageSz:  int32(pageSize),
			Total:   int32(total),
		},
	}, nil
}

func (s *PaymentService) HandleWebhook(ctx context.Context, eventType string, payload map[string]string) error {
	slog.Info("[Webhook] Processing webhook event", "event_type", eventType)

	switch eventType {
	case "payment_intent.succeeded", "payment.succeeded":
		paymentID, ok := payload["payment_id"]
		if !ok {
			paymentID = payload["payment_intent_id"]
		}
		orderID := payload["order_id"]
		userID := payload["user_id"]
		amount, _ := parseAmount(payload["amount"])

		slog.Info("[Webhook] Payment completed via webhook", "payment_id", paymentID, "order_id", orderID)

		if err := s.kafkaProducer.Publish(ctx, "payment.completed", map[string]interface{}{
			"payment_id": paymentID,
			"order_id":   orderID,
			"user_id":    userID,
			"amount":     amount,
			"currency":   payload["currency"],
		}); err != nil {
			slog.Warn("[Webhook] Failed to publish webhook event", "error", err)
		}

	case "payment_intent.payment_failed", "payment.failed":
		paymentID := payload["payment_id"]
		orderID := payload["order_id"]
		errorMessage := payload["error_message"]

		slog.Warn("[Webhook] Payment failed via webhook", "payment_id", paymentID, "error", errorMessage)

		if err := s.kafkaProducer.Publish(ctx, "payment.failed", map[string]interface{}{
			"payment_id":   paymentID,
			"order_id":     orderID,
			"error_message": errorMessage,
		}); err != nil {
			slog.Warn("[Webhook] Failed to publish failure event", "error", err)
		}

	case "refund.succeeded":
		paymentID := payload["payment_id"]
		slog.Info("[Webhook] Refund completed via webhook", "payment_id", paymentID)

	case "refund.failed":
		paymentID := payload["payment_id"]
		slog.Error("[Webhook] Refund failed via webhook", "payment_id", paymentID)

	default:
		slog.Warn("[Webhook] Unknown event type", "event_type", eventType)
	}

	return nil
}

func (s *PaymentService) HandleOrderConfirmed(ctx context.Context, event *kafka.OrderConfirmedEvent) error {
	slog.Info("[Kafka] Handling order.confirmed event", "order_id", event.OrderID)

	payment := &model.Payment{
		ID:        model.NewID(),
		OrderID:   event.OrderID,
		UserID:    event.UserID,
		Amount:    event.Amount,
		Currency:  event.Currency,
		Status:    string(paymentv1.PaymentStatus_PAYMENT_STATUS_PENDING),
		Provider:  string(paymentv1.PaymentProvider_PAYMENT_PROVIDER_STRIPE),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		slog.Error("[Kafka] Failed to create payment from order event", "error", err)
		return fmt.Errorf("failed to create payment: %w", err)
	}

	payment.Status = string(paymentv1.PaymentStatus_PAYMENT_STATUS_CREATED)
	payment.UpdatedAt = time.Now().UTC()
	s.paymentRepo.Update(ctx, payment)

	slog.Info("[Kafka] Auto-created payment from order.confirmed", "payment_id", payment.ID)
	return nil
}

func (s *PaymentService) handlePaymentFailure(ctx context.Context, payment *model.Payment, errorMessage string) {
	payment.Status = string(paymentv1.PaymentStatus_PAYMENT_STATUS_FAILED)
	payment.ProviderError = errorMessage
	payment.UpdatedAt = time.Now().UTC()
	s.paymentRepo.Update(ctx, payment)

	s.kafkaProducer.PublishPaymentFailed(ctx, payment.ID, payment.OrderID, payment.UserID, errorMessage)
	slog.Error("[Payment] Payment failed", "payment_id", payment.ID, "error", errorMessage)
}

type stripeResultAdapter struct {
	*stripe_client.PaymentResult
}

func (a stripeResultAdapter) GetProviderPaymentID() string { return a.PaymentResult.ProviderPaymentID }
func (a stripeResultAdapter) GetStatus() string           { return a.PaymentResult.Status }
func (a stripeResultAdapter) GetProviderError() string    { return a.PaymentResult.ProviderError }

type yoomoneyResultAdapter struct {
	paymentID string
	status    string
}

func (a yoomoneyResultAdapter) GetProviderPaymentID() string { return a.paymentID }
func (a yoomoneyResultAdapter) GetStatus() string           { return a.status }
func (a yoomoneyResultAdapter) GetProviderError() string    { return "" }

func parseAmount(s string) (int64, bool) {
	var amount int64
	_, err := fmt.Sscanf(s, "%d", &amount)
	return amount, err == nil
}
