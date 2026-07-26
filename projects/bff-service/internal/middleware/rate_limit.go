package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/ratelimit"
)

// RateLimitConfig holds rate limiter settings.
type RateLimitConfig struct {
	RPS    int
	Burst  int
	SkipPaths []string
}

// DefaultRateLimitConfig returns sensible defaults.
func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		RPS:    100,
		Burst:  200,
		SkipPaths: []string{"/health", "/ready", "/metrics"},
	}
}

// RateLimiter wraps the per-client rate limiters.
type RateLimiter struct {
	limiter  ratelimit.Limiter
	skipPaths []string
}

// NewRateLimiter creates a new rate limiter.
func NewRateLimiter(rps, burst int, skipPaths []string) *RateLimiter {
	lim := ratelimit.New(rps, ratelimit.Per(1*time.Second), ratelimit.Burst(burst))
	return &RateLimiter{
		limiter:   lim,
		skipPaths: skipPaths,
	}
}

// RateLimit returns a Gin middleware that applies rate limiting.
func (rl *RateLimiter) RateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, path := range rl.skipPaths {
			if c.Request.URL.Path == path {
				c.Next()
				return
			}
		}

		if !rl.limiter.Allow() {
			c.AbortWithStatusJSON(429, gin.H{
				"error":   "rate_limit_exceeded",
				"code":    429,
				"message": "Too many requests. Please try again later.",
			})
			return
		}
		c.Next()
	}
}
