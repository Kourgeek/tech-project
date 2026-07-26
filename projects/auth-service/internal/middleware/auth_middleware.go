package middleware

import (
	"context"
	"strings"
	"time"

	"auth-service/internal/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	authorizationHeader = "authorization"
	authorizationPrefix = "Bearer "
	userIDKey           = "user_id"
	emailKey            = "email"
)

// AuthMiddleware handles JWT authentication for gRPC requests.
type AuthMiddleware struct {
	authService *service.AuthService
}

// NewAuthMiddleware creates a new auth middleware.
func NewAuthMiddleware(authService *service.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
	}
}

// AuthRequired returns a gRPC unary interceptor that requires valid JWT.
func (m *AuthMiddleware) AuthRequired(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// Skip authentication for health checks and public endpoints
	if info.FullMethod == "/grpc.health.v1.Health/Check" ||
		info.FullMethod == "/grpc.health.v1.Health/Watch" ||
		info.FullMethod == "/auth.v1.AuthService/Login" ||
		info.FullMethod == "/auth.v1.AuthService/Register" ||
		info.FullMethod == "/auth.v1.AuthService/Refresh" ||
		info.FullMethod == "/auth.v1.AuthService/ForgotPassword" {
		return handler(ctx, req)
	}

	// Extract token from metadata
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	token := extractToken(md)
	if token == "" {
		return nil, status.Error(codes.Unauthenticated, "authorization token required")
	}

	// Validate token
	claims, err := m.authService.ValidateToken(ctx, token)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
	}

	// Add user info to context
	ctx = context.WithValue(ctx, userIDKey, claims.UserID)
	ctx = context.WithValue(ctx, emailKey, claims.Email)

	return handler(ctx, req)
}

// AuthOptional returns a gRPC unary interceptor that allows optional JWT.
func (m *AuthMiddleware) AuthOptional(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// Skip authentication for health checks
	if info.FullMethod == "/grpc.health.v1.Health/Check" ||
		info.FullMethod == "/grpc.health.v1.Health/Watch" {
		return handler(ctx, req)
	}

	// Extract token from metadata
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return handler(ctx, req)
	}

	token := extractToken(md)
	if token == "" {
		return handler(ctx, req)
	}

	// Validate token
	claims, err := m.authService.ValidateToken(ctx, token)
	if err != nil {
		return handler(ctx, req)
	}

	// Add user info to context
	ctx = context.WithValue(ctx, userIDKey, claims.UserID)
	ctx = context.WithValue(ctx, emailKey, claims.Email)

	return handler(ctx, req)
}

// GetUserIDFromContext extracts the user ID from the context.
func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(userIDKey).(string)
	return userID, ok
}

// GetEmailFromContext extracts the email from the context.
func GetEmailFromContext(ctx context.Context) (string, bool) {
	email, ok := ctx.Value(emailKey).(string)
	return email, ok
}

// RateLimitMiddleware handles rate limiting for gRPC requests.
type RateLimitMiddleware struct {
	// In production, use a proper rate limiter (e.g., Redis-based)
	// This is a placeholder implementation
}

// NewRateLimitMiddleware creates a new rate limiter middleware.
func NewRateLimitMiddleware() *RateLimitMiddleware {
	return &RateLimitMiddleware{}
}

// RateLimit returns a gRPC unary interceptor for rate limiting.
func (rl *RateLimitMiddleware) RateLimit(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// TODO: Implement proper rate limiting with Redis
	// For now, this is a placeholder that allows all requests

	// In production, you would:
	// 1. Get client IP or user ID
	// 2. Check rate limit in Redis
	// 3. Return error if limit exceeded
	// 4. Increment counter if within limit

	return handler(ctx, req)
}

// extractToken extracts the Bearer token from the authorization metadata.
func extractToken(md metadata.MD) string {
	authHeader := md.Get(authorizationHeader)
	if len(authHeader) == 0 {
		return ""
	}

	token := authHeader[0]
	if !strings.HasPrefix(token, authorizationPrefix) {
		return ""
	}

	return strings.TrimPrefix(token, authorizationPrefix)
}

// ExtractTokenFromHeader extracts the Bearer token from a raw authorization header value.
func ExtractTokenFromHeader(authorization string) string {
	if !strings.HasPrefix(authorization, authorizationPrefix) {
		return ""
	}
	return strings.TrimPrefix(authorization, authorizationPrefix)
}

// ExtractTokenFromBearer extracts the token from a Bearer string.
func ExtractTokenFromBearer(bearer string) (string, error) {
	if !strings.HasPrefix(bearer, authorizationPrefix) {
		return "", status.Error(codes.Unauthenticated, "invalid authorization format")
	}
	return strings.TrimPrefix(bearer, authorizationPrefix), nil
}

// ContextTimeout returns a context with timeout for gRPC requests.
func ContextTimeout(timeout time.Duration) func(context.Context, interface{}, *grpc.UnaryServerInfo, grpc.UnaryHandler) (interface{}, error) {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		return handler(ctx, req)
	}
}
