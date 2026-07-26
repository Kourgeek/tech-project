package handler

import (
	"github.com/gin-gonic/gin"
)

// UserHandler handles user-related endpoints.
type UserHandler struct{}

// NewUserHandler creates a new UserHandler.
func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

// GetMe handles GET /api/v1/users/me.
func (h *UserHandler) GetMe(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(401, gin.H{"error": "unauthorized", "message": "User ID not found in context"})
		return
	}

	// In production: aggregate from User Service via gRPC.
	c.JSON(200, gin.H{
		"user": gin.H{
			"id":          userID,
			"email":       "user@example.com",
			"first_name":  "John",
			"last_name":   "Doe",
			"phone":       "+1234567890",
			"avatar_url":  "",
			"role":        "user",
			"created_at":  0,
		},
		"addresses": []interface{}{},
		"wishlist":  []interface{}{},
	})
}
