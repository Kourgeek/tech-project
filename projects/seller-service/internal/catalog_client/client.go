package catalog_client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// CatalogClient handles communication with Catalog Service.
type CatalogClient struct {
	baseURL string
	client  *http.Client
}

// CatalogProduct represents a product from Catalog Service.
type CatalogProduct struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Slug         string   `json:"slug"`
	Description  string   `json:"description"`
	SKU          string   `json:"sku"`
	Barcode      string   `json:"barcode"`
	CategoryID   string   `json:"category_id"`
	BrandID      string   `json:"brand_id"`
	SellerID     string   `json:"seller_id"`
	Status       string   `json:"status"`
	Price        float64  `json:"price"`
	CompareAtPrice float64 `json:"compare_at_price"`
	CostPrice    float64  `json:"cost_price"`
	Quantity     int32    `json:"quantity"`
	IsActive     bool     `json:"is_active"`
	IsFeatured   bool     `json:"is_featured"`
	ImageURLs    []string `json:"image_urls"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}

// CatalogProductsResponse represents the response from Catalog Service.
type CatalogProductsResponse struct {
	Products   []CatalogProduct `json:"products"`
	Pagination PaginationInfo   `json:"pagination"`
}

// PaginationInfo holds pagination metadata.
type PaginationInfo struct {
	Page      int32 `json:"page"`
	PageSize  int32 `json:"page_size"`
	Total     int32 `json:"total"`
	TotalPages int32 `json:"total_pages"`
}

// NewCatalogClient creates a new CatalogClient.
func NewCatalogClient(host string, port int) *CatalogClient {
	return &CatalogClient{
		baseURL: fmt.Sprintf("http://%s:%d", host, port),
		client:  &http.Client{},
	}
}

// NotifySellerCreated notifies Catalog Service that a new seller has been registered.
func (c *CatalogClient) NotifySellerCreated(ctx context.Context, userID, sellerID string) error {
	url := fmt.Sprintf("%s/api/v1/sellers/%s", c.baseURL, sellerID)

	payload := map[string]interface{}{
		"user_id":  userID,
		"seller_id": sellerID,
		"event":    "seller.created",
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to notify catalog service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("catalog service returned status %d", resp.StatusCode)
	}

	return nil
}

// NotifySellerStatusChanged notifies Catalog Service about seller status changes.
func (c *CatalogClient) NotifySellerStatusChanged(ctx context.Context, sellerID, status string) error {
	url := fmt.Sprintf("%s/api/v1/sellers/%s/status", c.baseURL, sellerID)

	payload := map[string]interface{}{
		"seller_id": sellerID,
		"status":    status,
		"event":     "seller.status_changed",
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to notify catalog service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("catalog service returned status %d", resp.StatusCode)
	}

	return nil
}

// GetProductsBySeller retrieves products for a seller from Catalog Service.
func (c *CatalogClient) GetProductsBySeller(ctx context.Context, sellerID string, page, pageSize int, status, categoryID string) ([]*CatalogProduct, int64, error) {
	url := fmt.Sprintf("%s/api/v1/products", c.baseURL)

	params := fmt.Sprintf("?seller_id=%s&page=%d&page_size=%d", sellerID, page, pageSize)
	if status != "" {
		params += fmt.Sprintf("&status=%s", status)
	}
	if categoryID != "" {
		params += fmt.Sprintf("&category_id=%s", categoryID)
	}

	resp, err := c.client.Get(url + params)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch products: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, 0, nil
		}
	}

	var result CatalogProductsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, 0, fmt.Errorf("failed to decode response: %w", err)
	}

	products := make([]*CatalogProduct, 0, len(result.Products))
	for i := range result.Products {
		products = append(products, &result.Products[i])
	}

	return products, int64(result.Pagination.Total), nil
}

// UpdateProductStatus updates a product's status via Catalog Service.
func (c *CatalogClient) UpdateProductStatus(ctx context.Context, productID, status string) error {
	url := fmt.Sprintf("%s/api/v1/products/%s/status", c.baseURL, productID)

	payload := map[string]interface{}{
		"product_id": productID,
		"status":     status,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to update product status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("catalog service returned status %d", resp.StatusCode)
	}

	return nil
}
