package redis_client

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	CartPrefix       = "cart:"
	SavedPrefix      = "saved:"
	CartItemsKey     = "items"
	CartTotalItems   = "total_items"
	CartTotalPrice   = "total_price"
	CartUpdatedAtKey = "updated_at"
)

type Client struct {
	rdb     *redis.Client
	ctx     context.Context
	cartTTL time.Duration
	savedTTL time.Duration
}

func New(ctx context.Context, addr, password string, db int, cartTTL, savedTTL int) *Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		return &Client{rdb: rdb, ctx: ctx, cartTTL: time.Duration(cartTTL) * time.Second, savedTTL: time.Duration(savedTTL) * time.Second}
	}
	return &Client{rdb: rdb, ctx: ctx, cartTTL: time.Duration(cartTTL) * time.Second, savedTTL: time.Duration(savedTTL) * time.Second}
}

func (c *Client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

func (c *Client) IsAvailable() bool {
	if c.rdb == nil {
		return false
	}
	return c.rdb.Ping(c.ctx).Err() == nil
}

func (c *Client) Close() error {
	if c.rdb != nil {
		return c.rdb.Close()
	}
	return nil
}

func (c *Client) GetCartKey(userID string) string {
	return fmt.Sprintf("%s%s", CartPrefix, userID)
}

func (c *Client) GetSavedKey(userID string) string {
	return fmt.Sprintf("%s%s", SavedPrefix, userID)
}

func (c *Client) SaveCart(ctx context.Context, userID string, items []map[string]interface{}, totalItems int, totalPrice float64) error {
	key := c.GetCartKey(userID)

	data := map[string]interface{}{
		CartItemsKey:   items,
		CartTotalItems: totalItems,
		CartTotalPrice: totalPrice,
		CartUpdatedAtKey: time.Now().Unix(),
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal cart data: %w", err)
	}

	return c.rdb.Set(ctx, key, jsonData, c.cartTTL).Err()
}

func (c *Client) GetCart(ctx context.Context, userID string) (map[string]interface{}, error) {
	key := c.GetCartKey(userID)

	val, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	var data map[string]interface{}
	if err := json.Unmarshal(val, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cart data: %w", err)
	}

	return data, nil
}

func (c *Client) DeleteCart(ctx context.Context, userID string) error {
	key := c.GetCartKey(userID)
	return c.rdb.Del(ctx, key).Err()
}

func (c *Client) GetCartItems(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	data, err := c.GetCart(ctx, userID)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}

	itemsRaw, ok := data[CartItemsKey]
	if !ok {
		return nil, nil
	}

	items, ok := itemsRaw.([]interface{})
	if !ok {
		return nil, nil
	}

	result := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		if m, ok := item.(map[string]interface{}); ok {
			result = append(result, m)
		}
	}

	return result, nil
}

func (c *Client) GetCartTotalItems(ctx context.Context, userID string) (int, error) {
	data, err := c.GetCart(ctx, userID)
	if err != nil {
		return 0, err
	}
	if data == nil {
		return 0, nil
	}

	totalRaw, ok := data[CartTotalItems]
	if !ok {
		return 0, nil
	}

	switch v := totalRaw.(type) {
	case float64:
		return int(v), nil
	case int:
		return v, nil
	}

	return 0, nil
}

func (c *Client) GetCartTotalPrice(ctx context.Context, userID string) (float64, error) {
	data, err := c.GetCart(ctx, userID)
	if err != nil {
		return 0, err
	}
	if data == nil {
		return 0, nil
	}

	totalRaw, ok := data[CartTotalPrice]
	if !ok {
		return 0, nil
	}

	switch v := totalRaw.(type) {
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	}

	return 0, nil
}

func (c *Client) SaveForLater(ctx context.Context, userID string, productID string, data map[string]interface{}) error {
	key := c.GetSavedKey(userID)

	existing, err := c.rdb.HGetAll(ctx, key).Result()
	if err != nil && err != redis.Nil {
		return fmt.Errorf("failed to get saved items: %w", err)
	}

	if existing == nil {
		existing = make(map[string]string)
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal saved item: %w", err)
	}

	existing[productID] = string(jsonData)
	err = c.rdb.HSet(ctx, key, existing).Err()
	if err != nil {
		return fmt.Errorf("failed to save item: %w", err)
	}

	err = c.rdb.Expire(ctx, key, c.savedTTL).Err()
	if err != nil {
		return fmt.Errorf("failed to set TTL: %w", err)
	}

	return nil
}

func (c *Client) GetSavedItems(ctx context.Context, userID string) (map[string]map[string]interface{}, error) {
	key := c.GetSavedKey(userID)

	items, err := c.rdb.HGetAll(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get saved items: %w", err)
	}

	result := make(map[string]map[string]interface{})
	for productID, jsonData := range items {
		var data map[string]interface{}
		if err := json.Unmarshal([]byte(jsonData), &data); err != nil {
			continue
		}
		result[productID] = data
	}

	return result, nil
}

func (c *Client) MoveToCart(ctx context.Context, userID, productID string) error {
	savedKey := c.GetSavedKey(userID)
	jsonData, err := c.rdb.HGet(ctx, savedKey, productID).Result()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("saved item not found")
		}
		return fmt.Errorf("failed to get saved item: %w", err)
	}

	var itemData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonData), &itemData); err != nil {
		return fmt.Errorf("failed to unmarshal saved item: %w", err)
	}

	itemData["status"] = "in_cart"
	delete(itemData, "saved_at")

	err = c.rdb.HDel(ctx, savedKey, productID).Err()
	if err != nil {
		return fmt.Errorf("failed to remove from saved: %w", err)
	}

	cartKey := c.GetCartKey(userID)
	cartData, err := c.GetCart(ctx, userID)
	if err != nil || cartData == nil {
		cartData = map[string]interface{}{
			CartItemsKey:   []interface{}{},
			CartTotalItems: 0,
			CartTotalPrice: 0.0,
			CartUpdatedAtKey: time.Now().Unix(),
		}
	}

	itemsRaw, ok := cartData[CartItemsKey]
	if !ok {
		cartData[CartItemsKey] = []interface{}{itemData}
	} else {
		items, ok := itemsRaw.([]interface{})
		if !ok {
			items = []interface{}{}
		}
		items = append(items, itemData)
		cartData[CartItemsKey] = items
	}

	totalItems := cartData[CartTotalItems].(int) + 1
	cartData[CartTotalItems] = totalItems
	cartData[CartUpdatedAtKey] = time.Now().Unix()

	jsonDataOut, err := json.Marshal(cartData)
	if err != nil {
		return fmt.Errorf("failed to marshal cart: %w", err)
	}

	return c.rdb.Set(ctx, cartKey, jsonDataOut, c.cartTTL).Err()
}

func (c *Client) RemoveFromSaved(ctx context.Context, userID, productID string) error {
	key := c.GetSavedKey(userID)
	return c.rdb.HDel(ctx, key, productID).Err()
}
