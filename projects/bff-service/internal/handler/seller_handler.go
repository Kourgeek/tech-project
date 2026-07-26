package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// SellerHandler handles seller-related endpoints.
type SellerHandler struct{}

// NewSellerHandler creates a new SellerHandler.
func NewSellerHandler() *SellerHandler {
	return &SellerHandler{}
}

// GetSeller handles GET /api/v1/sellers/:id.
func (h *SellerHandler) GetSeller(c *gin.Context) {
	sellerID := c.Param("id")
	if sellerID == "" {
		c.JSON(400, gin.H{"error": "bad_request", "message": "seller id is required"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	_ = sellerID

	// In production: query Seller Service + Catalog Service via gRPC.
	c.JSON(200, gin.H{
		"seller": gin.H{
			"id":             sellerID,
			"name":           "Placeholder Seller",
			"description":    "Seller profile from seller service",
			"logo_url":       "",
			"avg_rating":     0.0,
			"product_count":  0,
			"total_reviews":  0,
			"is_verified":    false,
			"created_at":     "",
		},
		"products": []interface{}{},
		"pagination": gin.H{
			"page":       page,
			"page_size":  size,
			"total":      0,
			"total_pages": 0,
		},
	})
}
