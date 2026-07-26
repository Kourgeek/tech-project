package order

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// OrderModel represents the persistent order entity.
type OrderModel struct {
	ID                string        `db:"id" json:"id"`
	UserID            string        `db:"user_id" json:"user_id"`
	CartID            string        `db:"cart_id" json:"cart_id"`
	Status            string        `db:"status" json:"status"`
	TotalAmount       float64       `db:"total_amount" json:"total_amount"`
	Currency          string        `db:"currency" json:"currency"`
	Items             string        `db:"items" json:"items"`
	ShippingAddress   string        `db:"shipping_address" json:"shipping_address"`
	PaymentMethod     string        `db:"payment_method" json:"payment_method"`
	TrackingNumber    string        `db:"tracking_number" json:"tracking_number"`
	CancelledBy       string        `db:"cancelled_by" json:"cancelled_by"`
	CancellationReason string       `db:"cancellation_reason" json:"cancellation_reason"`
	CreatedAt         time.Time     `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time     `db:"updated_at" json:"updated_at"`
	CompletedAt       *time.Time    `db:"completed_at" json:"completed_at"`
	CancelledAt       *time.Time    `db:"cancelled_at" json:"cancelled_at"`
}

// OrderItemModel represents a line item in an order.
type OrderItemModel struct {
	ID         string  `db:"id" json:"id"`
	OrderID    string  `db:"order_id" json:"order_id"`
	ProductID  string  `db:"product_id" json:"product_id"`
	ProductName string `db:"product_name" json:"product_name"`
	SKU        string  `db:"sku" json:"sku"`
	Quantity   int32   `db:"quantity" json:"quantity"`
	UnitPrice  float64 `db:"unit_price" json:"unit_price"`
	TotalPrice float64 `db:"total_price" json:"total_price"`
	ImageURL   string  `db:"image_url" json:"image_url"`
}

// OrderStatusHistoryModel tracks status changes.
type OrderStatusHistoryModel struct {
	ID         string    `db:"id" json:"id"`
	OrderID   string    `db:"order_id" json:"order_id"`
	FromStatus string    `db:"from_status" json:"from_status"`
	ToStatus   string    `db:"to_status" json:"to_status"`
	ChangedBy  string    `db:"changed_by" json:"changed_by"`
	Reason     string    `db:"reason" json:"reason"`
	ChangedAt  time.Time `db:"changed_at" json:"changed_at"`
}

// CreateOrderInput holds the data needed to create an order.
type CreateOrderInput struct {
	UserID           string
	CartID           string
	Items            []OrderItemInput
	ShippingAddress  ShippingAddressInput
	PaymentMethod    string
}

// OrderItemInput holds the data for an order line item.
type OrderItemInput struct {
	ProductID   string
	ProductName string
	SKU         string
	Quantity    int32
	UnitPrice   float64
	ImageURL    string
}

// ShippingAddressInput holds the shipping address data.
type ShippingAddressInput struct {
	FullName   string
	Line1      string
	Line2      string
	City       string
	State      string
	PostalCode string
	Country    string
	Phone      string
}

// CreateOrderFromInput creates an OrderModel from input data.
func CreateOrderFromInput(input CreateOrderInput) *OrderModel {
	now := time.Now().UTC()
	return &OrderModel{
		ID:            uuid.New().String(),
		UserID:        input.UserID,
		CartID:        input.CartID,
		Status:        string(StatusPending),
		TotalAmount:   0,
		Currency:      "USD",
		PaymentMethod: input.PaymentMethod,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

// UpdateStatus updates the order status and returns the updated model.
func (o *OrderModel) UpdateStatus(newStatus OrderStatus, changedBy, reason string) *OrderModel {
	o.Status = string(newStatus)
	o.UpdatedAt = time.Now().UTC()

	if newStatus == StatusCompleted {
		t := time.Now().UTC()
		o.CompletedAt = &t
	}

	if newStatus == StatusCancelled {
		t := time.Now().UTC()
		o.CancelledAt = &t
		o.CancelledBy = changedBy
		o.CancellationReason = reason
	}

	return o
}

// CreateStatusHistoryEntry creates a status history record.
func (o *OrderModel) CreateStatusHistoryEntry(fromStatus, toStatus, changedBy, reason string) *OrderStatusHistoryModel {
	return &OrderStatusHistoryModel{
		ID:         uuid.New().String(),
		OrderID:    o.ID,
		FromStatus: fromStatus,
		ToStatus:   toStatus,
		ChangedBy:  changedBy,
		Reason:     reason,
		ChangedAt:  time.Now().UTC(),
	}
}

// Validate checks if the input is valid for order creation.
func (input *CreateOrderInput) Validate() error {
	if input.UserID == "" {
		return fmt.Errorf("user_id is required")
	}
	if input.CartID == "" {
		return fmt.Errorf("cart_id is required")
	}
	if len(input.Items) == 0 {
		return fmt.Errorf("order must have at least one item")
	}
	if input.ShippingAddress.City == "" {
		return fmt.Errorf("shipping city is required")
	}
	if input.ShippingAddress.PostalCode == "" {
		return fmt.Errorf("postal code is required")
	}
	if input.ShippingAddress.Country == "" {
		return fmt.Errorf("country is required")
	}
	return nil
}
