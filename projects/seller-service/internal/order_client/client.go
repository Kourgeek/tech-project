package order_client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// OrderClient handles communication with Order Service.
type OrderClient struct {
	baseURL string
	client  *http.Client
}

// OrderInfo represents an order from Order Service.
type OrderInfo struct {
	ID             string         `json:"id"`
	UserID         string         `json:"user_id"`
	SellerID       string         `json:"seller_id"`
	Status         string         `json:"status"`
	TotalAmount    float64        `json:"total_amount"`
	Currency       string         `json:"currency"`
	Items          []OrderItemInfo `json:"items"`
	ShippingAddr   *ShippingAddrInfo `json:"shipping_address"`
	TrackingNumber string         `json:"tracking_number"`
	CreatedAt      int64          `json:"created_at"`
	UpdatedAt      int64          `json:"updated_at"`
	CompletedAt    int64          `json:"completed_at"`
}

// OrderItemInfo represents an order item.
type OrderItemInfo struct {
	ID         string  `json:"id"`
	ProductID  string  `json:"product_id"`
	ProductName string `json:"product_name"`
	SKU        string  `json:"sku"`
	Quantity   int32   `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
	TotalPrice float64 `json:"total_price"`
	ImageURL   string  `json:"image_url"`
}

// ShippingAddrInfo represents a shipping address.
type ShippingAddrInfo struct {
	FullName   string `json:"full_name"`
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
	Phone      string `json:"phone"`
}

// OrdersResponse represents the response from Order Service.
type OrdersResponse struct {
	Orders     []OrderInfo      `json:"orders"`
	Pagination PaginationInfo   `json:"pagination"`
}

// OrderStatsResponse represents order statistics from Order Service.
type OrderStatsResponse struct {
	Total      int64            `json:"total"`
	Pending    int64            `json:"pending"`
	Processing int64            `json:"processing"`
	Shipped    int64            `json:"shipped"`
	Delivered  int64            `json:"delivered"`
	Cancelled  int64            `json:"cancelled"`
	Revenue    map[string]float64 `json:"revenue"`
}

// PaginationInfo holds pagination metadata.
type PaginationInfo struct {
	Page       int32 `json:"page"`
	PageSize   int32 `json:"page_size"`
	Total      int32 `json:"total"`
	TotalPages int32 `json:"total_pages"`
}

// NewOrderClient creates a new OrderClient.
func NewOrderClient(host string, port int) *OrderClient {
	return &OrderClient{
		baseURL: fmt.Sprintf("http://%s:%d", host, port),
		client:  &http.Client{},
	}
}

// GetOrdersBySeller retrieves orders for a seller from Order Service.
func (c *OrderClient) GetOrdersBySeller(ctx context.Context, sellerID, status string, page, pageSize int) ([]*OrderInfo, int64, error) {
	url := fmt.Sprintf("%s/api/v1/orders", c.baseURL)

	params := fmt.Sprintf("?seller_id=%s&page=%d&page_size=%d", sellerID, page, pageSize)
	if status != "" {
		params += fmt.Sprintf("&status=%s", status)
	}

	resp, err := c.client.Get(url + params)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch orders: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, 0, nil
	}

	var result OrdersResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, 0, fmt.Errorf("failed to decode response: %w", err)
	}

	orders := make([]*OrderInfo, 0, len(result.Orders))
	for i := range result.Orders {
		orders = append(orders, &result.Orders[i])
	}

	return orders, int64(result.Pagination.Total), nil
}

// UpdateOrderStatus updates an order's status via Order Service.
func (c *OrderClient) UpdateOrderStatus(ctx context.Context, orderID, status, trackingNumber string) error {
	url := fmt.Sprintf("%s/api/v1/orders/%s/status", c.baseURL, orderID)

	payload := map[string]interface{}{
		"order_id":         orderID,
		"status":           status,
		"tracking_number":  trackingNumber,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Note: Using http.Post for simplicity
	resp, err := c.client.Post(url, "application/json", nil)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("order service returned status %d", resp.StatusCode)
	}

	return nil
}

// GetSellerOrderStats retrieves order statistics for a seller from Order Service.
func (c *OrderClient) GetSellerOrderStats(ctx context.Context, sellerID, period string) (map[string]int64, map[string]float64, error) {
	url := fmt.Sprintf("%s/api/v1/orders/stats/seller/%s", c.baseURL, sellerID)

	if period != "" {
		url += fmt.Sprintf("?period=%s", period)
	}

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to fetch order stats: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return make(map[string]int64), make(map[string]float64), nil
	}

	var result OrderStatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, nil, fmt.Errorf("failed to decode response: %w", err)
	}

	orderCounts := map[string]int64{
		"total":      result.Total,
		"pending":    result.Pending,
		"processing": result.Processing,
		"shipped":    result.Shipped,
		"delivered":  result.Delivered,
		"cancelled":  result.Cancelled,
	}

	revenueMap := map[string]float64{}
	if result.Revenue != nil {
		for k, v := range result.Revenue {
			revenueMap[k] = v
		}
	}

	return orderCounts, revenueMap, nil
}
