package catalog_client

import (
	"context"
	"fmt"
	"net/http"
)

// CatalogClient handles communication with Catalog Service via gRPC.
type CatalogClient struct {
	baseURL string
	client  *http.Client
}

// CatalogProduct represents a product from Catalog Service.
type CatalogProduct struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	SKU         string  `json:"sku"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	IsActive    bool    `json:"is_active"`
	CategoryID  string  `json:"category_id"`
	BrandID     string  `json:"brand_id"`
	ImageURLs   []string `json:"image_urls"`
}

// CatalogProductResponse represents the response from Catalog Service.
type CatalogProductResponse struct {
	Product CatalogProduct `json:"product"`
}

// NewCatalogClient creates a new CatalogClient.
func NewCatalogClient(host string, port int) *CatalogClient {
	return &CatalogClient{
		baseURL: fmt.Sprintf("http://%s:%d", host, port),
		client:  &http.Client{},
	}
}

// GetProduct retrieves a product from Catalog Service.
func (c *CatalogClient) GetProduct(ctx context.Context, productID string) (*CatalogProduct, error) {
	if productID == "" {
		return nil, fmt.Errorf("product_id is required")
	}

	url := fmt.Sprintf("%s/api/v1/products/%s", c.baseURL, productID)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch product: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("catalog service returned status %d", resp.StatusCode)
	}

	var productResp CatalogProductResponse
	if err := json.NewDecoder(resp.Body).Decode(&productResp); err != nil {
		return nil, fmt.Errorf("failed to decode product response: %w", err)
	}

	return &productResp.Product, nil
}
