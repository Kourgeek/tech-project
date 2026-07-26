package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// ProductHandler handles product-related endpoints.
type ProductHandler struct {
	// In production, inject gRPC clients and cache here.
}

// NewProductHandler creates a new ProductHandler.
func NewProductHandler() *ProductHandler {
	return &ProductHandler{}
}

// GetProducts handles GET /api/v1/products.
func (h *ProductHandler) GetProducts(c *gin.Context) {
	query := c.Query("query")
	category := c.Query("category")
	brand := c.Query("brand")

	minPriceStr := c.Query("min_price")
	maxPriceStr := c.Query("max_price")

	sort := c.DefaultQuery("sort", "newest")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	var minPrice, maxPrice float32
	if minPriceStr != "" {
		if v, err := strconv.ParseFloat(minPriceStr, 32); err == nil {
			minPrice = float32(v)
		}
	}
	if maxPriceStr != "" {
		if v, err := strconv.ParseFloat(maxPriceStr, 32); err == nil {
			maxPrice = float32(v)
		}
	}

	_ = query
	_ = category
	_ = brand
	_ = minPrice
	_ = maxPrice
	_ = sort

	// In production: query catalog, search, and review/rating services,
	// check cache, aggregate results.
	c.JSON(200, gin.H{
		"products": []interface{}{},
		"pagination": gin.H{
			"page":       page,
			"page_size":  size,
			"total":      0,
			"total_pages": 0,
		},
	})
}

// GetProductDetails handles GET /api/v1/products/:id.
func (h *ProductHandler) GetProductDetails(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"error": "bad_request", "message": "product id is required"})
		return
	}

	// In production: check cache, query catalog + seller + review services.
	c.JSON(200, gin.H{
		"product": gin.H{
			"id":          id,
			"name":        "Placeholder Product",
			"description": "Product details from catalog service",
			"price":       0.0,
			"currency":    "USD",
			"is_active":   true,
		},
		"seller": gin.H{
			"id":           "seller_placeholder",
			"name":         "Placeholder Seller",
			"description":  "Seller info from seller service",
			"avg_rating":   0.0,
			"product_count": 0,
		},
		"delivery": gin.H{
			"method":         "standard",
			"estimated_days": 5,
			"cost":           0.0,
		},
		"reviews": []interface{}{},
	})
}
