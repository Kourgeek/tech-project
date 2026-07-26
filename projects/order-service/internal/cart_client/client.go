package cart_client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// CartClient handles communication with Cart Service via gRPC.
type CartClient struct {
	baseURL string
	client  *http.Client
}

// CartItem represents an item in the cart.
type CartItem struct {
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	SKU         string  `json:"sku"`
	Quantity    int32   `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	ImageURL    string  `json:"image_url"`
}

// CartResponse represents the response from Cart Service.
type CartResponse struct {
	CartID string      `json:"cart_id"`
	UserID string      `json:"user_id"`
	Items  []CartItem  `json:"items"`
	Total  float64     `json:"total"`
	Currency string   `json:"currency"`
}

// NewCartClient creates a new CartClient.
func NewCartClient(host string, port int) *CartClient {
	return &CartClient{
		baseURL: fmt.Sprintf("http://%s:%d", host, port),
		client:  &http.Client{},
	}
}

// GetCartItems retrieves items from a specific cart.
func (c *CartClient) GetCartItems(ctx context.Context, cartID string) ([]CartItem, error) {
	if cartID == "" {
		return nil, fmt.Errorf("cart_id is required")
	}

	url := fmt.Sprintf("%s/api/v1/carts/%s", c.baseURL, cartID)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch cart: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("cart not found: %s", cartID)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cart service returned status %d", resp.StatusCode)
	}

	var cartResp CartResponse
	if err := json.NewDecoder(resp.Body).Decode(&cartResp); err != nil {
		return nil, fmt.Errorf("failed to decode cart response: %w", err)
	}

	return cartResp.Items, nil
}
