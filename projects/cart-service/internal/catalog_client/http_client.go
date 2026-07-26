package catalog_client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	pb "cart-service/proto/gen/cart/v1"
)

// CatalogClient defines the interface for catalog service communication.
type CatalogClient interface {
	GetProduct(ctx context.Context, productID string) (*pb.ProductDetail, error)
	GetProducts(ctx context.Context, productIDs []string) ([]*pb.ProductDetail, error)
}

// HTTPClient implements CatalogClient via HTTP.
type HTTPClient struct {
	baseURL  string
	http     *http.Client
	timeout  time.Duration
}

// NewHTTPClient creates a new HTTP catalog client.
func NewHTTPClient(baseURL string) (*HTTPClient, error) {
	return &HTTPClient{
		baseURL: baseURL,
		http: &http.Client{
			Timeout: 5 * time.Second,
		},
		timeout: 5 * time.Second,
	}, nil
}

// GetProduct fetches a single product from the catalog service.
func (c *HTTPClient) GetProduct(ctx context.Context, productID string) (*pb.ProductDetail, error) {
	url := fmt.Sprintf("%s/api/products/%s", c.baseURL, productID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch product: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("product not found: %s", productID)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var product struct {
		ID             string   `json:"id"`
		Name           string   `json:"name"`
		SKU            string   `json:"sku"`
		Description    string   `json:"description"`
		Price          float64  `json:"price"`
		CompareAtPrice float64  `json:"compare_at_price"`
		CategoryID     string   `json:"category_id"`
		BrandID        string   `json:"brand_id"`
		Status         string   `json:"status"`
		IsActive       bool     `json:"is_active"`
		ImageURLs      []string `json:"image_urls"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &pb.ProductDetail{
		Id:             product.ID,
		Name:           product.Name,
		Sku:            product.SKU,
		Description:    product.Description,
		Price:          product.Price,
		CompareAtPrice: product.CompareAtPrice,
		CategoryId:     product.CategoryID,
		BrandId:        product.BrandID,
		Status:         product.Status,
		IsActive:       product.IsActive,
		ImageUrls:      product.ImageURLs,
	}, nil
}

// GetProducts fetches multiple products from the catalog service.
func (c *HTTPClient) GetProducts(ctx context.Context, productIDs []string) ([]*pb.ProductDetail, error) {
	if len(productIDs) == 0 {
		return nil, nil
	}

	// Fetch products one by one (can be optimized with batch endpoint)
	var products []*pb.ProductDetail
	for _, id := range productIDs {
		product, err := c.GetProduct(ctx, id)
		if err != nil {
			continue // Skip missing products
		}
		products = append(products, product)
	}

	return products, nil
}
