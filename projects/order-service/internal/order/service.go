package order

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"order-service/internal/cart_client"
	"order-service/internal/catalog_client"
	"order-service/internal/kafka_publisher"
)

// OrderService handles order business logic.
type OrderService struct {
	repo           *OrderRepository
	kafkaPublisher *kafka_publisher.KafkaPublisher
	cartClient     *cart_client.CartClient
	catalogClient  *catalog_client.CatalogClient
}

// NewOrderService creates a new OrderService.
func NewOrderService(
	repo *OrderRepository,
	kafkaPublisher *kafka_publisher.KafkaPublisher,
	cartClient *cart_client.CartClient,
	catalogClient *catalog_client.CatalogClient,
) *OrderService {
	return &OrderService{
		repo:           repo,
		kafkaPublisher: kafkaPublisher,
		cartClient:     cartClient,
		catalogClient:  catalogClient,
	}
}

// CreateOrder creates a new order from a cart.
func (s *OrderService) CreateOrder(ctx context.Context, input *CreateOrderInput) (*OrderModel, error) {
	// Validate input
	if err := input.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Fetch cart items from Cart Service
	cartItems, err := s.cartClient.GetCartItems(ctx, input.CartID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch cart items: %w", err)
	}

	if len(cartItems) == 0 {
		return nil, fmt.Errorf("cart is empty")
	}

	// Validate product availability via Catalog Service
	var orderItems []OrderItemInput
	var totalAmount float64

	for _, cartItem := range cartItems {
		// Check product availability
		product, err := s.catalogClient.GetProduct(ctx, cartItem.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to check product %s: %w", cartItem.ProductID, err)
		}
		if product == nil {
			return nil, fmt.Errorf("product %s not found in catalog", cartItem.ProductID)
		}
		if !product.IsActive {
			return nil, fmt.Errorf("product %s is not active", cartItem.ProductID)
		}
		if product.Quantity < int(cartItem.Quantity) {
			return nil, fmt.Errorf("insufficient stock for product %s: available %d, requested %d",
				cartItem.ProductID, product.Quantity, cartItem.Quantity)
		}

		// Calculate item total
		itemTotal := cartItem.UnitPrice * float64(cartItem.Quantity)
		totalAmount += itemTotal

		orderItems = append(orderItems, OrderItemInput{
			ProductID:   cartItem.ProductID,
			ProductName: cartItem.ProductName,
			SKU:         cartItem.SKU,
			Quantity:    cartItem.Quantity,
			UnitPrice:   cartItem.UnitPrice,
			ImageURL:    cartItem.ImageURL,
		})
	}

	// Create order model
	order := CreateOrderFromInput(CreateOrderInput{
		UserID:        input.UserID,
		CartID:        input.CartID,
		Items:         orderItems,
		ShippingAddress: input.ShippingAddress,
		PaymentMethod: input.PaymentMethod,
	})
	order.TotalAmount = totalAmount

	// Persist order
	if err := s.repo.Create(ctx, order, orderItems); err != nil {
		return nil, fmt.Errorf("failed to persist order: %w", err)
	}

	// Publish order created event
	event := OrderCreatedEvent{
		OrderID:      order.ID,
		UserID:       order.UserID,
		CartID:       order.CartID,
		TotalAmount:  totalAmount,
		Currency:     order.Currency,
		ItemCount:    len(orderItems),
		Status:       string(StatusPending),
		Timestamp:    time.Now().UTC().Unix(),
	}
	if err := s.kafkaPublisher.PublishOrderCreated(ctx, &event); err != nil {
		// Log error but don't fail the order creation
		fmt.Printf("WARN: failed to publish order created event: %v\n", err)
	}

	return order, nil
}

// GetOrder retrieves an order by ID.
func (s *OrderService) GetOrder(ctx context.Context, orderID string) (*OrderModel, error) {
	if orderID == "" {
		return nil, fmt.Errorf("order_id is required")
	}

	order, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	if order == nil {
		return nil, fmt.Errorf("order not found: %s", orderID)
	}

	return order, nil
}

// GetUserOrders returns paginated orders for a user.
func (s *OrderService) GetUserOrders(ctx context.Context, userID string, page, pageSize int, status string) ([]*OrderModel, int64, error) {
	if userID == "" {
		return nil, 0, fmt.Errorf("user_id is required")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	orders, total, err := s.repo.GetByUserID(ctx, userID, page, pageSize, status)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user orders: %w", err)
	}

	return orders, total, nil
}

// CancelOrder cancels an order.
func (s *OrderService) CancelOrder(ctx context.Context, orderID, userID, reason string) error {
	if orderID == "" {
		return fmt.Errorf("order_id is required")
	}
	if userID == "" {
		return fmt.Errorf("user_id is required")
	}

	// Get current order status
	order, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("failed to get order: %w", err)
	}
	if order == nil {
		return fmt.Errorf("order not found: %s", orderID)
	}

	// Check if order belongs to user
	if order.UserID != userID {
		return fmt.Errorf("order does not belong to user")
	}

	// Check if order can be cancelled
	if order.Status != string(StatusPending) && order.Status != string(StatusProcessing) {
		return fmt.Errorf("order cannot be cancelled in status: %s", order.Status)
	}

	// Cancel in repository
	if err := s.repo.CancelOrder(ctx, orderID, userID, reason); err != nil {
		return fmt.Errorf("failed to cancel order: %w", err)
	}

	// Publish status changed event
	event := OrderStatusChangedEvent{
		OrderID:      orderID,
		UserID:       userID,
		FromStatus:   order.Status,
		ToStatus:     string(StatusCancelled),
		CancelledBy:  userID,
		Reason:       reason,
		Timestamp:    time.Now().UTC().Unix(),
	}
	if err := s.kafkaPublisher.PublishOrderStatusChanged(ctx, &event); err != nil {
		fmt.Printf("WARN: failed to publish status changed event: %v\n", err)
	}

	return nil
}

// UpdateOrderStatus updates the order status (used internally/by admin).
func (s *OrderService) UpdateOrderStatus(ctx context.Context, orderID, newStatus, changedBy, reason string) (*OrderModel, error) {
	if orderID == "" {
		return nil, fmt.Errorf("order_id is required")
	}
	if newStatus == "" {
		return nil, fmt.Errorf("status is required")
	}

	// Validate status
	if !IsValidStatus(OrderStatus(newStatus)) {
		return nil, fmt.Errorf("invalid status: %s", newStatus)
	}

	// Get current order
	order, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	if order == nil {
		return nil, fmt.Errorf("order not found: %s", orderID)
	}

	currentStatus := OrderStatus(order.Status)
	newStatusVal := OrderStatus(newStatus)

	// Validate transition
	if !CanTransition(currentStatus, newStatusVal) {
		return nil, fmt.Errorf("invalid status transition from %s to %s", currentStatus, newStatusVal)
	}

	// Update status
	if err := s.repo.UpdateStatus(ctx, orderID, newStatus, changedBy, reason); err != nil {
		return nil, fmt.Errorf("failed to update status: %w", err)
	}

	// Publish status changed event
	event := OrderStatusChangedEvent{
		OrderID:      orderID,
		UserID:       order.UserID,
		FromStatus:   string(currentStatus),
		ToStatus:     newStatus,
		ChangedBy:    changedBy,
		Reason:       reason,
		Timestamp:    time.Now().UTC().Unix(),
	}
	if err := s.kafkaPublisher.PublishOrderStatusChanged(ctx, &event); err != nil {
		fmt.Printf("WARN: failed to publish status changed event: %v\n", err)
	}

	// Return updated order
	updatedOrder, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated order: %w", err)
	}

	return updatedOrder, nil
}

// ==================== Kafka Events ====================

// OrderCreatedEvent represents the order.created Kafka event.
type OrderCreatedEvent struct {
	OrderID      string    `json:"order_id"`
	UserID       string    `json:"user_id"`
	CartID       string    `json:"cart_id"`
	TotalAmount  float64   `json:"total_amount"`
	Currency     string    `json:"currency"`
	ItemCount    int       `json:"item_count"`
	Status       string    `json:"status"`
	Timestamp    int64     `json:"timestamp"`
	Items        []OrderItemJSON `json:"items,omitempty"`
}

// OrderStatusChangedEvent represents the order.status_changed Kafka event.
type OrderStatusChangedEvent struct {
	OrderID      string `json:"order_id"`
	UserID       string `json:"user_id"`
	FromStatus   string `json:"from_status"`
	ToStatus     string `json:"to_status"`
	ChangedBy    string `json:"changed_by,omitempty"`
	Reason       string `json:"reason,omitempty"`
	Timestamp    int64  `json:"timestamp"`
}

// OrderItemJSON is a JSON-serializable order item.
type OrderItemJSON struct {
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	SKU         string  `json:"sku"`
	Quantity    int32   `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	TotalPrice  float64 `json:"total_price"`
}

// ToJSON serializes an OrderCreatedEvent to JSON.
func (e *OrderCreatedEvent) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

// ToJSON serializes an OrderStatusChangedEvent to JSON.
func (e *OrderStatusChangedEvent) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}
