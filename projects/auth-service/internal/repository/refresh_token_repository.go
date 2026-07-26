package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// RefreshTokenRepository handles refresh token storage in Redis.
type RefreshTokenRepository struct {
	redisClient *redis.Client
	ctx         context.Context
}

// NewRefreshTokenRepository creates a new refresh token repository.
func NewRefreshTokenRepository(redisClient *redis.Client) *RefreshTokenRepository {
	return &RefreshTokenRepository{
		redisClient: redisClient,
		ctx:         context.Background(),
	}
}

// Save stores a refresh token in Redis with expiration.
func (r *RefreshTokenRepository) Save(token, userID string, expiration time.Duration) error {
	key := fmt.Sprintf("refresh_token:%s", token)
	err := r.redisClient.Set(r.ctx, key, userID, expiration).Err()
	if err != nil {
		return fmt.Errorf("failed to save refresh token: %w", err)
	}
	return nil
}

// Get retrieves a refresh token's user ID from Redis.
func (r *RefreshTokenRepository) Get(token string) (string, error) {
	key := fmt.Sprintf("refresh_token:%s", token)
	userID, err := r.redisClient.Get(r.ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get refresh token: %w", err)
	}
	return userID, nil
}

// Invalidate removes a refresh token from Redis (blacklisting).
func (r *RefreshTokenRepository) Invalidate(token string) error {
	key := fmt.Sprintf("refresh_token:%s", token)
	err := r.redisClient.Del(r.ctx, key).Err()
	if err == redis.Nil {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to invalidate refresh token: %w", err)
	}
	return nil
}

// Exists checks if a refresh token exists in Redis.
func (r *RefreshTokenRepository) Exists(token string) (bool, error) {
	key := fmt.Sprintf("refresh_token:%s", token)
	exists, err := r.redisClient.Exists(r.ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check refresh token: %w", err)
	}
	return exists > 0, nil
}

// InvalidateByUserID removes all refresh tokens for a user.
func (r *RefreshTokenRepository) InvalidateByUserID(userID uuid.UUID) error {
	pattern := fmt.Sprintf("refresh_token:*")
	keys, err := r.redisClient.Keys(r.ctx, pattern).Result()
	if err != nil {
		return fmt.Errorf("failed to get keys: %w", err)
	}

	for _, key := range keys {
		uid, err := r.redisClient.Get(r.ctx, key).Result()
		if err == nil && uid == userID.String() {
			r.redisClient.Del(r.ctx, key)
		}
	}
	return nil
}

// Blacklist adds a token to the blacklist.
func (r *RefreshTokenRepository) Blacklist(token string, expiration time.Duration) error {
	key := fmt.Sprintf("blacklisted_token:%s", token)
	err := r.redisClient.Set(r.ctx, key, "blacklisted", expiration).Err()
	if err != nil {
		return fmt.Errorf("failed to blacklist token: %w", err)
	}
	return nil
}

// IsBlacklisted checks if a token is blacklisted.
func (r *RefreshTokenRepository) IsBlacklisted(token string) (bool, error) {
	key := fmt.Sprintf("blacklisted_token:%s", token)
	exists, err := r.redisClient.Exists(r.ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check blacklist: %w", err)
	}
	return exists > 0, nil
}

// SavePasswordResetToken stores a password reset token in Redis.
func (r *RefreshTokenRepository) SavePasswordResetToken(token, email string, expiration time.Duration) error {
	key := fmt.Sprintf("password_reset:%s", token)
	err := r.redisClient.Set(r.ctx, key, email, expiration).Err()
	if err != nil {
		return fmt.Errorf("failed to save password reset token: %w", err)
	}
	return nil
}

// GetPasswordResetToken retrieves a password reset token's email.
func (r *RefreshTokenRepository) GetPasswordResetToken(token string) (string, error) {
	key := fmt.Sprintf("password_reset:%s", token)
	email, err := r.redisClient.Get(r.ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get password reset token: %w", err)
	}
	return email, nil
}

// DeletePasswordResetToken removes a password reset token.
func (r *RefreshTokenRepository) DeletePasswordResetToken(token string) error {
	key := fmt.Sprintf("password_reset:%s", token)
	err := r.redisClient.Del(r.ctx, key).Err()
	if err == redis.Nil {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to delete password reset token: %w", err)
	}
	return nil
}
