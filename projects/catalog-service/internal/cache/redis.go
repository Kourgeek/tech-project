package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	ProductDetailPrefix = "product:detail:"
	CategoryTreePrefix  = "category:tree:"
	CategoryDetailPrefix = "category:detail:"
	TTLProductDetail    = 5 * time.Minute
	TTLCategoryTree     = 10 * time.Minute
	TTLCategoryDetail   = 10 * time.Minute
)

type Cache struct {
	client *redis.Client
	ctx    context.Context
}

func NewCache(ctx context.Context, addr string, password string, db int) *Cache {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		// Redis is optional; log warning but don't fail
		return &Cache{client: client, ctx: ctx}
	}
	return &Cache{client: client, ctx: ctx}
}

func (c *Cache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *Cache) SetProductDetail(ctx context.Context, productID string, data []byte) error {
	key := ProductDetailPrefix + productID
	return c.client.Set(ctx, key, data, TTLProductDetail).Err()
}

func (c *Cache) GetProductDetail(ctx context.Context, productID string) ([]byte, error) {
	key := ProductDetailPrefix + productID
	return c.client.Get(ctx, key).Bytes()
}

func (c *Cache) DeleteProductDetail(ctx context.Context, productID string) error {
	key := ProductDetailPrefix + productID
	return c.client.Del(ctx, key).Err()
}

func (c *Cache) SetCategoryTree(ctx context.Context, data []byte) error {
	key := CategoryTreePrefix + "root"
	return c.client.Set(ctx, key, data, TTLCategoryTree).Err()
}

func (c *Cache) GetCategoryTree(ctx context.Context) ([]byte, error) {
	key := CategoryTreePrefix + "root"
	return c.client.Get(ctx, key).Bytes()
}

func (c *Cache) DeleteCategoryTree(ctx context.Context) error {
	key := CategoryTreePrefix + "root"
	return c.client.Del(ctx, key).Err()
}

func (c *Cache) SetCategoryDetail(ctx context.Context, categoryID string, data []byte) error {
	key := CategoryDetailPrefix + categoryID
	return c.client.Set(ctx, key, data, TTLCategoryDetail).Err()
}

func (c *Cache) GetCategoryDetail(ctx context.Context, categoryID string) ([]byte, error) {
	key := CategoryDetailPrefix + categoryID
	return c.client.Get(ctx, key).Bytes()
}

func (c *Cache) DeleteCategoryDetail(ctx context.Context, categoryID string) error {
	key := CategoryDetailPrefix + categoryID
	return c.client.Del(ctx, key).Err()
}

func (c *Cache) Close() error {
	return c.client.Close()
}

func (c *Cache) IsAvailable() bool {
	if c.client == nil {
		return false
	}
	err := c.client.Ping(c.ctx).Err()
	return err == nil
}

func (c *Cache) IncrHits() {
	if c.client == nil {
		return
	}
	c.client.Incr(c.ctx, "cache:hits")
}

func (c *Cache) IncrMisses() {
	if c.client == nil {
		return
	}
	c.client.Incr(c.ctx, "cache:misses")
}
