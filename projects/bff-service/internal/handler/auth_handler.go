package handler

import (
	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct{}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler() *AuthHandler {
	return &AuthHandler{}
}

// Login handles POST /api/v1/auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "bad_request", "message": "Invalid request body"})
		return
	}

	// In production: proxy to Auth Service via gRPC.
	c.JSON(200, gin.H{
		"access_token":  "placeholder-jwt-token",
		"refresh_token": "placeholder-refresh-token",
		"token_type":    "bearer",
		"expires_in":    3600,
	})
}

// Register handles POST /api/v1/auth/register.
func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Email     string `json:"email" binding:"required,email"`
		Password  string `json:"password" binding:"required,min=8"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Phone     string `json:"phone"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "bad_request", "message": "Invalid request body"})
		return
	}

	// In production: proxy to Auth Service via gRPC.
	c.JSON(201, gin.H{
		"id":          "usr_placeholder",
		"email":       req.Email,
		"first_name":  req.FirstName,
		"last_name":   req.LastName,
		"phone":       req.Phone,
		"role":        "user",
	})
}
