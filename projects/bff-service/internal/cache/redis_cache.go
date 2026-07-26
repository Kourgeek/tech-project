package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache wraps Redis operations for the BFF service.
type Cache struct {
	client *redis.Client
	prefix string
}

// NewCache creates a new Redis cache instance.
func NewCache(ctx context.Context, addr, password string, db int, prefix string) (*Cache, error) {
	c := &Cache{
		prefix: prefix,
	}

	c.client = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	if err := c.client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	return c, nil
}

// GetKey returns the full Redis key with prefix.
func (c *Cache) GetKey(key string) string {
	return fmt.Sprintf("%s%s", c.prefix, key)
}

// Get retrieves a value from cache and unmarshals it.
func (c *Cache) Get(ctx context.Context, key string, target interface{}) error {
	fullKey := c.GetKey(key)
	data, err := c.client.Get(ctx, fullKey).Bytes()
	if err == redis.Nil {
		return ErrCacheMiss
	}
	if err != nil {
		return fmt.Errorf("cache get failed: %w", err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("cache unmarshal failed: %w", err)
	}
	return nil
}

// Set stores a value in cache with TTL.
func (c *Cache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	fullKey := c.GetKey(key)
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache marshal failed: %w", err)
	}
	if err := c.client.Set(ctx, fullKey, data, ttl).Err(); err != nil {
		return fmt.Errorf("cache set failed: %w", err)
	}
	return nil
}

// Delete removes a key from cache.
func (c *Cache) Delete(ctx context.Context, key string) error {
	fullKey := c.GetKey(key)
	return c.client.Del(ctx, fullKey).Err()
}

// Exists checks if a key exists in cache.
func (c *Cache) Exists(ctx context.Context, key string) (bool, error) {
	fullKey := c.GetKey(key)
	result, err := c.client.Exists(ctx, fullKey).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

// Clear removes all keys with the current prefix.
func (c *Cache) Clear(ctx context.Context) error {
	cursor := uint64(0)
	for {
		keys, nextCursor, err := c.client.Scan(ctx, cursor, c.prefix+"*", 100).Result()
		if err != nil {
			return fmt.Errorf("cache scan failed: %w", err)
		}
		if len(keys) > 0 {
			if err := c.client.Del(ctx, keys...).Err(); err != nil {
				return fmt.Errorf("cache delete failed: %w", err)
			}
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}

// Close closes the Redis connection.
func (c *Cache) Close() error {
	return c.client.Close()
}

// ErrCacheMiss is returned when a cache key is not found.
var ErrCacheMiss = fmt.Errorf("cache miss")
