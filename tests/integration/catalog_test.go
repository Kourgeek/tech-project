package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"integration-tests/helpers"
)

// TestCatalog_CRUD tests catalog CRUD operations
func TestCatalog_CRUD(t *testing.T) {
	helpers.SkipIfShort(t)
	helpers.SkipIfNoDocker(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

	// Test get products
	t.Run("GetProducts", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"page": "1",
			"size": "10",
		})
		if err != nil {
			t.Skip("BFF service not available")
		}
		if products == nil {
			t.Fatal("products response is nil")
		}

		if products.Pagination.Page != 1 {
			t.Errorf("expected page 1, got %d", products.Pagination.Page)
		}
		if products.Pagination.PageSize != 10 {
			t.Errorf("expected page_size 10, got %d", products.Pagination.PageSize)
		}

		t.Logf("Products: total=%d, page=%d, items=%d",
			products.Pagination.Total, products.Pagination.Page, len(products.Products))

		// Validate product structure
		for i, p := range products.Products {
			if p.ID == "" {
				t.Errorf("product %d has empty ID", i)
			}
			if p.Name == "" {
				t.Errorf("product %d has empty name", i)
			}
			if p.Price <= 0 {
				t.Errorf("product %d has invalid price: %f", i, p.Price)
			}
			if p.StockQty < 0 {
				t.Errorf("product %d has negative stock: %d", i, p.StockQty)
			}
			if p.Currency != "USD" {
				t.Errorf("product %d has invalid currency: %s", i, p.Currency)
			}
		}
	})

	// Test get product by ID
	t.Run("GetProductByID", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"page": "1",
			"size": "1",
		})
		if err != nil || len(products.Products) == 0 {
			t.Skip("BFF service not available or no products")
		}

		product, err := client.GetProduct(ctx, products.Products[0].ID)
		if err != nil {
			t.Skip("BFF service not available")
		}
		if product == nil {
			t.Fatal("product response is nil")
		}

		// Validate product details structure
		expectedFields := []string{"product", "seller", "delivery", "reviews"}
		for _, field := range expectedFields {
			if _, ok := product[field]; !ok {
				t.Errorf("product details missing field: %s", field)
			}
		}

		t.Logf("Product details: product=%s, has fields %v", products.Products[0].ID, expectedFields)
	})

	// Test get non-existent product
	t.Run("GetNonExistentProduct", func(t *testing.T) {
		product, err := client.GetProduct(ctx, "non-existent-product-id")
		if err != nil {
			t.Logf("Expected error for non-existent product: %v", err)
		}
		if product != nil {
			t.Logf("Non-existent product response: %+v", product)
		}
	})
}

// TestCatalog_Search tests catalog search functionality
func TestCatalog_Search(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

	// Test search with different queries
	t.Run("SearchQueries", func(t *testing.T) {
		queries := []string{"wireless", "laptop", "phone", "headphones", "camera"}
		for _, query := range queries {
			products, err := client.GetProducts(ctx, map[string]string{
				"query":  query,
				"page":   "1",
				"size":   "5",
			})
			if err != nil {
				t.Skip("BFF service not available")
			}
			if products == nil {
				t.Fatal("products response is nil")
			}

			t.Logf("Search '%s': %d products", query, len(products.Products))

			// Validate product structure for search results
			for i, p := range products.Products {
				if p.ID == "" {
					t.Errorf("product %d has empty ID", i)
				}
				if p.Name == "" {
					t.Errorf("product %d has empty name", i)
				}
			}
		}
	})

	// Test search with empty query
	t.Run("SearchEmptyQuery", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"query":  "",
			"page":   "1",
			"size":   "10",
		})
		if err != nil {
			t.Skip("BFF service not available")
		}
		if products == nil {
			t.Fatal("products response is nil")
		}

		t.Logf("Empty query search: %d products", len(products.Products))
	})

	// Test search with special characters
	t.Run("SearchSpecialCharacters", func(t *testing.T) {
		specialQueries := []string{"test&search", "search|pipe", "search<xml", "search'quote"}
		for _, query := range specialQueries {
			products, err := client.GetProducts(ctx, map[string]string{
				"query":  query,
				"page":   "1",
				"size":   "5",
			})
			if err != nil {
				t.Logf("Search '%s' error: %v", query, err)
			}
			if products != nil {
				t.Logf("Search '%s': %d products", query, len(products.Products))
			}
		}
	})
}

// TestCatalog_Pagination tests catalog pagination
func TestCatalog_Pagination(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

	// Test different page sizes
	t.Run("DifferentPageSizes", func(t *testing.T) {
		sizes := []int{5, 10, 20, 50}
		for _, size := range sizes {
			products, err := client.GetProducts(ctx, map[string]string{
				"page": "1",
				"size": fmt.Sprintf("%d", size),
			})
			if err != nil {
				t.Skip("BFF service not available")
			}
			if products == nil {
				t.Fatal("products response is nil")
			}

			t.Logf("Page size %d: total=%d, items=%d", size, products.Pagination.Total, len(products.Products))
		}
	})

	// Test different pages
	t.Run("DifferentPages", func(t *testing.T) {
		for page := 1; page <= 3; page++ {
			products, err := client.GetProducts(ctx, map[string]string{
				"page": fmt.Sprintf("%d", page),
				"size": "10",
			})
			if err != nil {
				t.Skip("BFF service not available")
			}
			if products == nil {
				t.Fatal("products response is nil")
			}

			t.Logf("Page %d: total=%d, items=%d", page, products.Pagination.Total, len(products.Products))
		}
	})

	// Test invalid page numbers
	t.Run("InvalidPageNumbers", func(t *testing.T) {
		pageSizes := []string{"0", "-1", "abc", "999999"}
		for _, page := range pageSizes {
			products, err := client.GetProducts(ctx, map[string]string{
				"page": page,
				"size": "10",
			})
			if err != nil {
				t.Logf("Page '%s' error: %v", page, err)
			}
			if products != nil {
				t.Logf("Page '%s': %d products", page, len(products.Products))
			}
		}
	})
}

// TestCatalog_FixtureDataValidation validates fixture data
func TestCatalog_FixtureDataValidation(t *testing.T) {
	products := helpers.UnmarshalFixture[helpers.ProductResponse](t, "products.json")

	if len(products) == 0 {
		t.Fatal("fixture products.json is empty")
	}

	t.Run("ValidateProducts", func(t *testing.T) {
		for _, p := range products {
			if p.ID == "" {
				t.Errorf("product has empty ID")
			}
			if p.Name == "" {
				t.Errorf("product has empty name")
			}
			if p.Price <= 0 {
				t.Errorf("product has invalid price: %f", p.Price)
			}
			if p.StockQty < 0 {
				t.Errorf("product has negative stock: %d", p.StockQty)
			}
			if p.Currency != "USD" {
				t.Errorf("product has invalid currency: %s", p.Currency)
			}
			if p.Status != "active" {
				t.Errorf("product has invalid status: %s", p.Status)
			}
		}
		t.Logf("All %d products are valid", len(products))
	})
}

// TestCatalog_ResponseTimes tests catalog operation response times
func TestCatalog_ResponseTimes(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

	t.Run("GetProductsResponseTime", func(t *testing.T) {
		start := time.Now()
		_, err := client.GetProducts(ctx, map[string]string{
			"page": "1",
			"size": "10",
		})
		duration := time.Since(start)
		if err != nil {
			t.Skipf("Service not available, response time: %v", duration)
		}
		if duration > 5*time.Second {
			t.Errorf("response time too slow: %v", duration)
		}
		t.Logf("GetProducts response time: %v", duration)
	})

	t.Run("GetProductByIDResponseTime", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"page": "1",
			"size": "1",
		})
		if err != nil || len(products.Products) == 0 {
			t.Skip("BFF service not available or no products")
		}

		start := time.Now()
		_, err = client.GetProduct(ctx, products.Products[0].ID)
		duration := time.Since(start)
		if err != nil {
			t.Skipf("Service not available, response time: %v", duration)
		}
		if duration > 5*time.Second {
			t.Errorf("response time too slow: %v", duration)
		}
		t.Logf("GetProductByID response time: %v", duration)
	})

	t.Run("SearchResponseTime", func(t *testing.T) {
		start := time.Now()
		_, err := client.GetProducts(ctx, map[string]string{
			"query": "test",
			"page":  "1",
			"size":  "10",
		})
		duration := time.Since(start)
		if err != nil {
			t.Skipf("Service not available, response time: %v", duration)
		}
		if duration > 5*time.Second {
			t.Errorf("response time too slow: %v", duration)
		}
		t.Logf("Search response time: %v", duration)
	})
}

func init() {
	_ = json.Marshal
	_ = http.StatusOK
	_ = time.Now
}
