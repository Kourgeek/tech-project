package handler

import (
	"context"

	"payment-service/internal/config"
	"payment-service/internal/kafka/consumer"
	"payment-service/internal/kafka/producer"
	"payment-service/internal/repository"
	"payment-service/internal/service"
	"payment-service/internal/stripe_client"
	paymentv1 "projects/payment-service/proto/gen/payment/v1"
)

type PaymentHandler struct {
	paymentv1.UnimplementedPaymentServiceServer
	svc        *service.PaymentService
	cfg        *config.Config
	consumer   *consumer.Consumer
	kafkaTopic string
}

func NewPaymentHandler(
	cfg *config.Config,
	paymentRepo *repository.PaymentRepository,
	methodRepo *repository.PaymentMethodRepository,
	refundRepo *repository.RefundRepository,
	stripeClient *stripe_client.Client,
	yoomoneyClient *stripe_client.YooMoneyClient,
	kafkaProducer *producer.Producer,
) *PaymentHandler {
	svc := service.NewPaymentService(paymentRepo, methodRepo, refundRepo, stripeClient, yoomoneyClient, kafkaProducer)

	handler := &PaymentHandler{
		svc:        svc,
		cfg:        cfg,
		kafkaTopic: cfg.KafkaTopic,
	}

	return handler
}

func (h *PaymentHandler) CreatePayment(ctx context.Context, req *paymentv1.CreatePaymentRequest) (*paymentv1.Payment, error) {
	return h.svc.CreatePayment(ctx, req)
}

func (h *PaymentHandler) ConfirmPayment(ctx context.Context, req *paymentv1.ConfirmPaymentRequest) (*paymentv1.Payment, error) {
	return h.svc.ConfirmPayment(ctx, req)
}

func (h *PaymentHandler) GetPayment(ctx context.Context, req *paymentv1.GetPaymentRequest) (*paymentv1.Payment, error) {
	return h.svc.GetPayment(ctx, req)
}

func (h *PaymentHandler) RefundPayment(ctx context.Context, req *paymentv1.RefundPaymentRequest) (*paymentv1.Refund, error) {
	return h.svc.RefundPayment(ctx, req)
}

func (h *PaymentHandler) GetUserPayments(ctx context.Context, req *paymentv1.GetUserPaymentsRequest) (*paymentv1.PaymentList, error) {
	return h.svc.GetUserPayments(ctx, req)
}

func (h *PaymentHandler) Webhook(ctx context.Context, req *paymentv1.WebhookRequest) (*paymentv1.WebhookResponse, error) {
	eventType := req.EventType
	payload := req.Payload

	if err := h.svc.HandleWebhook(ctx, eventType, payload); err != nil {
		return &paymentv1.WebhookResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &paymentv1.WebhookResponse{
		Success: true,
		Message: "webhook processed successfully",
	}, nil
}
