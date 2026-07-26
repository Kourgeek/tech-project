package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// OrderHandler handles order-related endpoints.
type OrderHandler struct{}

// NewOrderHandler creates a new OrderHandler.
func NewOrderHandler() *OrderHandler {
	return &OrderHandler{}
}

// Checkout handles POST /api/v1/orders.
func (h *OrderHandler) Checkout(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(401, gin.H{"error": "unauthorized", "message": "User ID not found in context"})
		return
	}

	var req struct {
		CartID          string `json:"cart_id" binding:"required"`
		ShippingAddress struct {
			FullName   string `json:"full_name" binding:"required"`
			Line1      string `json:"line1" binding:"required"`
			Line2      string `json:"line2"`
			City       string `json:"city" binding:"required"`
			State      string `json:"state"`
			PostalCode string `json:"postal_code" binding:"required"`
			Country    string `json:"country" binding:"required"`
			Phone      string `json:"phone" binding:"required"`
		} `json:"shipping_address" binding:"required"`
		PaymentMethod string `json:"payment_method" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "bad_request", "message": "Invalid request body"})
		return
	}

	// In production: aggregate from Cart, Order, Payment, Notification services.
	c.JSON(201, gin.H{
		"order_id":     "ord_placeholder",
		"user_id":      userID,
		"status":       "pending",
		"total_amount": 0.0,
		"currency":     "USD",
		"created_at":   0,
	})
}

// GetOrders handles GET /api/v1/orders.
func (h *OrderHandler) GetOrders(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(401, gin.H{"error": "unauthorized", "message": "User ID not found in context"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	status := c.Query("status")

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	_ = userID
	_ = status

	// In production: query Order Service via gRPC.
	c.JSON(200, gin.H{
		"orders": []interface{}{},
		"pagination": gin.H{
			"page":       page,
			"page_size":  size,
			"total":      0,
			"total_pages": 0,
		},
	})
}

// GetOrderStatus handles GET /api/v1/checkout/:orderId/status.
func (h *OrderHandler) GetOrderStatus(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(401, gin.H{"error": "unauthorized", "message": "User ID not found in context"})
		return
	}

	orderID := c.Param("orderId")
	if orderID == "" {
		c.JSON(400, gin.H{"error": "bad_request", "message": "orderId is required"})
		return
	}

	_ = userID

	// In production: query Order Service via gRPC.
	c.JSON(200, gin.H{
		"order_id":        orderID,
		"user_id":         userID,
		"status":          "pending",
		"tracking_number": "",
		"estimated_delivery": "",
		"updated_at":      0,
	})
}
