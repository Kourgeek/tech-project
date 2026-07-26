package handler

import (
	"github.com/gin-gonic/gin"
)

// CartHandler handles cart-related endpoints.
type CartHandler struct{}

// NewCartHandler creates a new CartHandler.
func NewCartHandler() *CartHandler {
	return &CartHandler{}
}

// GetCart handles GET /api/v1/cart.
func (h *CartHandler) GetCart(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(401, gin.H{"error": "unauthorized", "message": "User ID not found in context"})
		return
	}

	// In production: fetch from Cart Service via gRPC, check cache.
	c.JSON(200, gin.H{
		"cart_id":       "cart_placeholder",
		"user_id":       userID,
		"items":         []interface{}{},
		"subtotal":      0.0,
		"shipping_cost": 0.0,
		"total":         0.0,
		"currency":      "USD",
	})
}

// AddItem handles POST /api/v1/cart/items.
func (h *CartHandler) AddItem(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(401, gin.H{"error": "unauthorized", "message": "User ID not found in context"})
		return
	}

	var req struct {
		ProductID string `json:"product_id" binding:"required"`
		Quantity  int32  `json:"quantity" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "bad_request", "message": "Invalid request body"})
		return
	}

	// In production: proxy to Cart Service via gRPC with live pricing.
	c.JSON(200, gin.H{
		"cart_id": "cart_placeholder",
		"item": gin.H{
			"product_id":  req.ProductID,
			"user_id":     userID,
			"quantity":    req.Quantity,
			"unit_price":  0.0,
			"total_price": 0.0,
			"is_available": true,
		},
	})
}
