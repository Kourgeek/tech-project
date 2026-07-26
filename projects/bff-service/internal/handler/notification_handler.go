package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// NotificationHandler handles notification-related endpoints.
type NotificationHandler struct{}

// NewNotificationHandler creates a new NotificationHandler.
func NewNotificationHandler() *NotificationHandler {
	return &NotificationHandler{}
}

// GetNotifications handles GET /api/v1/notifications.
func (h *NotificationHandler) GetNotifications(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(401, gin.H{"error": "unauthorized", "message": "User ID not found in context"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	unreadOnly := c.Query("unread_only") == "true"

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	_ = userID
	_ = unreadOnly

	// In production: query Notification Service via gRPC.
	c.JSON(200, gin.H{
		"notifications": []interface{}{},
		"pagination": gin.H{
			"page":       page,
			"page_size":  size,
			"total":      0,
			"total_pages": 0,
		},
		"unread_count": 0,
	})
}
