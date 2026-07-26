package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// JWTClaim represents a minimal JWT payload.
type JWTClaim struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Expire int64  `json:"exp"`
}

// JWTConfig holds JWT middleware settings.
type JWTConfig struct {
	Secret     string
	Issuer     string
	Expiry     int
	AuthRoutes []string
}

// DefaultJWTConfig returns a JWT config with sensible defaults.
func DefaultJWTConfig() JWTConfig {
	return JWTConfig{
		Secret: "bff-default-secret-change-in-production",
		Issuer: "bff-service",
		Expiry: 3600,
		AuthRoutes: []string{
			"/api/v1/auth/login",
			"/api/v1/auth/register",
			"/health",
			"/ready",
			"/metrics",
		},
	}
}

// JWTAuth returns a Gin middleware that validates JWT tokens.
func JWTAuth(cfg JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, route := range cfg.AuthRoutes {
			if matchesRoute(c.Request.URL.Path, route) {
				c.Next()
				return
			}
		}

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			abortJSON(c, 401, gin.H{"error": "unauthorized", "message": "Authorization header is required"})
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			abortJSON(c, 401, gin.H{"error": "unauthorized", "message": "Invalid authorization format"})
			return
		}

		claim, err := validateToken(tokenString, cfg.Secret, cfg.Issuer)
		if err != nil {
			abortJSON(c, 401, gin.H{"error": "unauthorized", "message": "Invalid or expired token"})
			return
		}

		if claim.Expire > 0 && time.Now().Unix() > claim.Expire {
			abortJSON(c, 401, gin.H{"error": "unauthorized", "message": "Token has expired"})
			return
		}

		c.Set("user_id", claim.UserID)
		c.Set("email", claim.Email)
		c.Set("role", claim.Role)
		c.Next()
	}
}

func matchesRoute(path, pattern string) bool {
	if pattern == "*" {
		return true
	}
	prefix := strings.TrimSuffix(pattern, "*")
	return strings.HasPrefix(path, prefix)
}

func abortJSON(c *gin.Context, status int, body gin.H) {
	c.AbortWithStatusJSON(status, body)
}
