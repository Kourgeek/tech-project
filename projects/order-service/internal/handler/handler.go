package handler

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"order-service/internal/order"
	"order-service/internal/kafka_publisher"
	"order-service/internal/cart_client"
	"order-service/internal/catalog_client"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	orderv1 "projects/order-service/proto/gen/order/v1"
)

// OrderHandler implements the OrderService gRPC service.
type OrderHandler struct {
	orderv1.UnimplementedOrderServiceServer
	orderSvc     *order.OrderService
	kafkaPublisher *kafka_publisher.KafkaPublisher
	cartClient   *cart_client.CartClient
	catalogClient *catalog_client.CatalogClient
}

// NewOrderHandler creates a new OrderHandler.
func NewOrderHandler(
	orderSvc *order.OrderService,
	kafkaPublisher *kafka_publisher.KafkaPublisher,
	cartClient *cart_client.CartClient,
	catalogClient *catalog_client.CatalogClient,
) *OrderHandler {
	return &OrderHandler{
		orderSvc:     orderSvc,
		kafkaPublisher: kafkaPublisher,
		cartClient:   cartClient,
		catalogClient: catalogClient,
	}
}

// CreateOrder handles the CreateOrder gRPC request.
func (h *OrderHandler) CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (*orderv1.Order, error) {
	slog.Info("CreateOrder request", "user_id", req.GetUserId(), "cart_id", req.GetCartId())

	shippingAddr := req.GetShippingAddress()
	input := &order.CreateOrderInput{
		UserID:   req.GetUserId(),
		CartID:   req.GetCartId(),
		PaymentMethod: req.GetPaymentMethod(),
		ShippingAddress: order.ShippingAddressInput{
			FullName:   shippingAddr.GetFullName(),
			Line1:      shippingAddr.GetLine1(),
			Line2:      shippingAddr.GetLine2(),
			City:       shippingAddr.GetCity(),
			State:      shippingAddr.GetState(),
			PostalCode: shippingAddr.GetPostalCode(),
			Country:    shippingAddr.GetCountry(),
			Phone:      shippingAddr.GetPhone(),
		},
	}

	result, err := h.orderSvc.CreateOrder(ctx, input)
	if err != nil {
		slog.Error("CreateOrder failed", "error", err)
		return nil, status.Errorf(codes.Internal, "failed to create order: %v", err)
	}

	slog.Info("Order created successfully", "order_id", result.ID)
	return toProtoOrder(result, nil), nil
}

// GetOrder handles the GetOrder gRPC request.
func (h *OrderHandler) GetOrder(ctx context.Context, req *orderv1.GetOrderRequest) (*orderv1.Order, error) {
	slog.Info("GetOrder request", "order_id", req.GetOrderId())

	order, err := h.orderSvc.GetOrder(ctx, req.GetOrderId())
	if err != nil {
		slog.Error("GetOrder failed", "error", err)
		if err.Error() == fmt.Sprintf("order not found: %s", req.GetOrderId()) {
			return nil, status.Errorf(codes.NotFound, "order not found: %s", req.GetOrderId())
		}
		return nil, status.Errorf(codes.Internal, "failed to get order: %v", err)
	}

	return toProtoOrder(order, nil), nil
}

// GetUserOrders handles the GetUserOrders gRPC request.
func (h *OrderHandler) GetUserOrders(ctx context.Context, req *orderv1.GetUserOrdersRequest) (*orderv1.GetUserOrdersResponse, error) {
	slog.Info("GetUserOrders request", "user_id", req.GetUserId(), "page", req.GetPage(), "page_size", req.GetPageSize())

	orders, total, err := h.orderSvc.GetUserOrders(ctx, req.GetUserId(), int(req.GetPage()), int(req.GetPageSize()), req.GetStatus())
	if err != nil {
		slog.Error("GetUserOrders failed", "error", err)
		return nil, status.Errorf(codes.Internal, "failed to get user orders: %v", err)
	}

	protoOrders := make([]*orderv1.Order, 0, len(orders))
	for _, o := range orders {
		protoOrders = append(protoOrders, toProtoOrder(o, nil))
	}

	totalPages := int32(total / int64(req.GetPageSize()))
	if total%int64(req.GetPageSize()) > 0 {
		totalPages++
	}

	return &orderv1.GetUserOrdersResponse{
		Orders: protoOrders,
		Pagination: &orderv1.Pagination{
			Page:      req.GetPage(),
			PageSize:  req.GetPageSize(),
			Total:     int32(total),
			TotalPages: totalPages,
		},
	}, nil
}

// CancelOrder handles the CancelOrder gRPC request.
func (h *OrderHandler) CancelOrder(ctx context.Context, req *orderv1.CancelOrderRequest) (*orderv1.CancelOrderResponse, error) {
	slog.Info("CancelOrder request", "order_id", req.GetOrderId(), "user_id", req.GetUserId())

	err := h.orderSvc.CancelOrder(ctx, req.GetOrderId(), req.GetUserId(), req.GetReason())
	if err != nil {
		slog.Error("CancelOrder failed", "error", err)
		msg := err.Error()
		if msg == fmt.Sprintf("order does not belong to user") {
			return nil, status.Errorf(codes.PermissionDenied, "%s", msg)
		}
		if msg == fmt.Sprintf("order cannot be cancelled in status: %s", req.GetOrderId()) {
			return nil, status.Errorf(codes.FailedPrecondition, "%s", msg)
		}
		return nil, status.Errorf(codes.Internal, "failed to cancel order: %v", err)
	}

	slog.Info("Order cancelled successfully", "order_id", req.GetOrderId())
	return &orderv1.CancelOrderResponse{
		Success: true,
		Message: "Order cancelled successfully",
	}, nil
}

// UpdateOrderStatus handles the UpdateOrderStatus gRPC request.
func (h *OrderHandler) UpdateOrderStatus(ctx context.Context, req *orderv1.UpdateOrderStatusRequest) (*orderv1.Order, error) {
	slog.Info("UpdateOrderStatus request", "order_id", req.GetOrderId(), "status", req.GetStatus())

	result, err := h.orderSvc.UpdateOrderStatus(ctx, req.GetOrderId(), req.GetStatus(), "admin", "")
	if err != nil {
		slog.Error("UpdateOrderStatus failed", "error", err)
		if err.Error() == fmt.Sprintf("order not found: %s", req.GetOrderId()) {
			return nil, status.Errorf(codes.NotFound, "order not found: %s", req.GetOrderId())
		}
		if contains(err.Error(), "invalid status transition") {
			return nil, status.Errorf(codes.FailedPrecondition, "%s", err.Error())
		}
		return nil, status.Errorf(codes.Internal, "failed to update order status: %v", err)
	}

	slog.Info("Order status updated successfully", "order_id", req.GetOrderId(), "new_status", req.GetStatus())
	return toProtoOrder(result, nil), nil
}

// toProtoOrder converts an OrderModel to a protobuf Order.
func toProtoOrder(m *order.OrderModel, items []*order.OrderItemModel) *orderv1.Order {
	proto := &orderv1.Order{
		Id:               m.ID,
		UserId:           m.UserID,
		CartId:           m.CartID,
		Status:           m.Status,
		TotalAmount:      m.TotalAmount,
		Currency:         m.Currency,
		PaymentMethod:    m.PaymentMethod,
		TrackingNumber:   m.TrackingNumber,
		CancelledBy:      m.CancelledBy,
		CancellationReason: m.CancellationReason,
		CreatedAt:        m.CreatedAt.Unix(),
		UpdatedAt:        m.UpdatedAt.Unix(),
	}

	if m.CompletedAt != nil {
		proto.CompletedAt = m.CompletedAt.Unix()
	}
	if m.CancelledAt != nil {
		proto.CancelledAt = m.CancelledAt.Unix()
	}

	if m.ShippingAddress != "" {
		proto.ShippingAddress = &orderv1.ShippingAddress{}
	}

	if items != nil {
		proto.Items = make([]*orderv1.OrderItem, 0, len(items))
		for _, item := range items {
			proto.Items = append(proto.Items, &orderv1.OrderItem{
				Id:         item.ID,
				ProductId:  item.ProductID,
				ProductName: item.ProductName,
				Sku:        item.SKU,
				Quantity:   item.Quantity,
				UnitPrice:  item.UnitPrice,
				TotalPrice: item.TotalPrice,
				ImageUrl:   item.ImageURL,
			})
		}
	}

	return proto
}

// contains checks if a string contains a substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsAt(s, substr))
}

func containsAt(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// RegisterOrderService registers the OrderService on a gRPC server.
func RegisterOrderService(grpcServer *grpc.Server, handler *OrderHandler) {
	orderv1.RegisterOrderServiceServer(grpcServer, handler)
}
