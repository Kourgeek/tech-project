package redis_cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	userCachePrefix    = "user:profile:"
	userCacheTTL       = 15 * time.Minute
	addressesCachePrefix = "user:addresses:"
	addressesCacheTTL  = 10 * time.Minute
	wishlistCachePrefix = "user:wishlist:"
	wishlistCacheTTL   = 10 * time.Minute
)

type Cache struct {
	client *redis.Client
}

func NewCache(client *redis.Client) *Cache {
	return &Cache{client: client}
}

func (c *Cache) GetUserProfile(ctx context.Context, userID string) ([]byte, error) {
	key := userCachePrefix + userID
	data, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cache get user profile: %w", err)
	}
	return data, nil
}

func (c *Cache) SetUserProfile(ctx context.Context, userID string, data []byte) error {
	key := userCachePrefix + userID
	return c.client.SetEx(ctx, key, data, userCacheTTL).Err()
}

func (c *Cache) DeleteUserProfile(ctx context.Context, userID string) error {
	key := userCachePrefix + userID
	return c.client.Del(ctx, key).Err()
}

func (c *Cache) GetUserAddresses(ctx context.Context, userID string) ([]byte, error) {
	key := addressesCachePrefix + userID
	data, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cache get addresses: %w", err)
	}
	return data, nil
}

func (c *Cache) SetUserAddresses(ctx context.Context, userID string, data []byte) error {
	key := addressesCachePrefix + userID
	return c.client.SetEx(ctx, key, data, addressesCacheTTL).Err()
}

func (c *Cache) DeleteUserAddresses(ctx context.Context, userID string) error {
	key := addressesCachePrefix + userID
	return c.client.Del(ctx, key).Err()
}

func (c *Cache) GetUserWishlist(ctx context.Context, userID string) ([]byte, error) {
	key := wishlistCachePrefix + userID
	data, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cache get wishlist: %w", err)
	}
	return data, nil
}

func (c *Cache) SetUserWishlist(ctx context.Context, userID string, data []byte) error {
	key := wishlistCachePrefix + userID
	return c.client.SetEx(ctx, key, data, wishlistCacheTTL).Err()
}

func (c *Cache) DeleteUserWishlist(ctx context.Context, userID string) error {
	key := wishlistCachePrefix + userID
	return c.client.Del(ctx, key).Err()
}

func (c *Cache) MarshalJSON(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

func (c *Cache) UnmarshalJSON(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}
