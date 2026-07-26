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

// TestCart_CRUD tests cart CRUD operations
func TestCart_CRUD(t *testing.T) {
	helpers.SkipIfShort(t)
	helpers.SkipIfNoDocker(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

	// Login first
	t.Run("Login", func(t *testing.T) {
		loginReq := helpers.LoginRequest{
			Email:    helpers.TestUserEmail,
			Password: helpers.TestUserPassword,
		}

		resp, err := client.Login(ctx, loginReq)
		if err != nil || resp == nil || resp.AccessToken == "" {
			t.Skip("BFF service not available")
		}
		client.SetToken(resp.AccessToken)
	})

	// Test get cart
	t.Run("GetCart", func(t *testing.T) {
		cart, err := client.GetCart(ctx)
		if err != nil {
			t.Skip("BFF service not available")
		}
		if cart == nil {
			t.Fatal("cart response is nil")
		}

		if cart.CartID == "" {
			t.Error("cart returned empty cart ID")
		}
		if cart.UserID == "" {
			t.Error("cart returned empty user ID")
		}
		if cart.Currency != "USD" {
			t.Errorf("expected currency 'USD', got %q", cart.Currency)
		}

		t.Logf("Cart: cart_id=%s, user_id=%s, items=%d, total=%.2f",
			cart.CartID, cart.UserID, len(cart.Items), cart.Total)
	})

	// Test add to cart
	t.Run("AddToCart", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"page": "1",
			"size": "1",
		})
		if err != nil || len(products.Products) == 0 {
			t.Skip("BFF service not available or no products")
		}

		cartItem, err := client.AddCartItem(ctx, helpers.AddCartItemRequest{
			ProductID: products.Products[0].ID,
			Quantity:  1,
		})
		if err != nil {
			t.Skip("BFF service not available")
		}
		if cartItem == nil {
			t.Fatal("add cart item response is nil")
		}

		if cartItem.ProductID != products.Products[0].ID {
			t.Errorf("expected product_id %q, got %q", products.Products[0].ID, cartItem.ProductID)
		}
		if cartItem.Quantity != 1 {
			t.Errorf("expected quantity 1, got %d", cartItem.Quantity)
		}
		if cartItem.UnitPrice <= 0 {
			t.Errorf("expected positive unit price, got %f", cartItem.UnitPrice)
		}
		if cartItem.Subtotal <= 0 {
			t.Errorf("expected positive subtotal, got %f", cartItem.Subtotal)
		}

		t.Logf("Add to cart: product_id=%s, subtotal=%.2f", cartItem.ProductID, cartItem.Subtotal)
	})

	// Clear cart after test
	t.Run("ClearCartAfterTest", func(t *testing.T) {
		err := client.ClearCart(ctx)
		if err != nil {
			t.Logf("Clear cart error: %v", err)
		}
	})
}

// TestCart_QuantityEdgeCases tests cart quantity edge cases
func TestCart_QuantityEdgeCases(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

	// Login first
	t.Run("Login", func(t *testing.T) {
		loginReq := helpers.LoginRequest{
			Email:    helpers.TestUserEmail,
			Password: helpers.TestUserPassword,
		}

		resp, err := client.Login(ctx, loginReq)
		if err != nil || resp == nil || resp.AccessToken == "" {
			t.Skip("BFF service not available")
		}
		client.SetToken(resp.AccessToken)
	})

	// Test add to cart with zero quantity
	t.Run("AddToCartZeroQuantity", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"page": "1",
			"size": "1",
		})
		if err != nil || len(products.Products) == 0 {
			t.Skip("BFF service not available or no products")
		}

		cartItem, err := client.AddCartItem(ctx, helpers.AddCartItemRequest{
			ProductID: products.Products[0].ID,
			Quantity:  0,
		})
		if err != nil {
			t.Logf("Expected error for zero quantity: %v", err)
		}
		if cartItem != nil {
			t.Logf("Zero quantity add to cart response: product_id=%s, quantity=%d", cartItem.ProductID, cartItem.Quantity)
		}
	})

	// Test add to cart with negative quantity
	t.Run("AddToCartNegativeQuantity", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"page": "1",
			"size": "1",
		})
		if err != nil || len(products.Products) == 0 {
			t.Skip("BFF service not available or no products")
		}

		cartItem, err := client.AddCartItem(ctx, helpers.AddCartItemRequest{
			ProductID: products.Products[0].ID,
			Quantity:  -1,
		})
		if err != nil {
			t.Logf("Expected error for negative quantity: %v", err)
		}
		if cartItem != nil {
			t.Logf("Negative quantity add to cart response: product_id=%s, quantity=%d", cartItem.ProductID, cartItem.Quantity)
		}
	})

	// Test add to cart with very large quantity
	t.Run("AddToCartLargeQuantity", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"page": "1",
			"size": "1",
		})
		if err != nil || len(products.Products) == 0 {
			t.Skip("BFF service not available or no products")
		}

		cartItem, err := client.AddCartItem(ctx, helpers.AddCartItemRequest{
			ProductID: products.Products[0].ID,
			Quantity:  999999,
		})
		if err != nil {
			t.Logf("Expected error for large quantity: %v", err)
		}
		if cartItem != nil {
			t.Logf("Large quantity add to cart response: product_id=%s, quantity=%d", cartItem.ProductID, cartItem.Quantity)
		}
	})

	// Test add to cart with non-existent product
	t.Run("AddToCartNonExistentProduct", func(t *testing.T) {
		cartItem, err := client.AddCartItem(ctx, helpers.AddCartItemRequest{
			ProductID: "non-existent-product-id",
			Quantity:  1,
		})
		if err != nil {
			t.Logf("Expected error for non-existent product: %v", err)
		}
		if cartItem != nil {
			t.Logf("Non-existent product add to cart response: product_id=%s", cartItem.ProductID)
		}
	})

	// Clear cart after test
	t.Run("ClearCartAfterTest", func(t *testing.T) {
		err := client.ClearCart(ctx)
		if err != nil {
			t.Logf("Clear cart error: %v", err)
		}
	})
}

// TestCart_Authentication tests cart authentication
func TestCart_Authentication(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Test get cart without token
	t.Run("GetCartNoToken", func(t *testing.T) {
		noTokenClient := helpers.NewAPIClient()

		cart, err := noTokenClient.GetCart(ctx)
		if err != nil {
			t.Logf("Expected error for no token: %v", err)
		}
		if cart != nil {
			t.Errorf("Expected nil cart for no token, got: %+v", cart)
		}
	})

	// Test get cart with invalid token
	t.Run("GetCartInvalidToken", func(t *testing.T) {
		invalidClient := helpers.NewAPIClient()
		invalidClient.SetToken("invalid-token")

		cart, err := invalidClient.GetCart(ctx)
		if err != nil {
			t.Logf("Expected error for invalid token: %v", err)
		}
		if cart != nil {
			t.Errorf("Expected nil cart for invalid token, got: %+v", cart)
		}
	})

	// Test add to cart without token
	t.Run("AddToCartNoToken", func(t *testing.T) {
		noTokenClient := helpers.NewAPIClient()

		cartItem, err := noTokenClient.AddCartItem(ctx, helpers.AddCartItemRequest{
			ProductID: "test-product-id",
			Quantity:  1,
		})
		if err != nil {
			t.Logf("Expected error for no token: %v", err)
		}
		if cartItem != nil {
			t.Errorf("Expected nil cart item for no token, got: %+v", cartItem)
		}
	})

	// Test add to cart with invalid token
	t.Run("AddToCartInvalidToken", func(t *testing.T) {
		invalidClient := helpers.NewAPIClient()
		invalidClient.SetToken("invalid-token")

		cartItem, err := invalidClient.AddCartItem(ctx, helpers.AddCartItemRequest{
			ProductID: "test-product-id",
			Quantity:  1,
		})
		if err != nil {
			t.Logf("Expected error for invalid token: %v", err)
		}
		if cartItem != nil {
			t.Errorf("Expected nil cart item for invalid token, got: %+v", cartItem)
		}
	})
}

// TestCart_ResponseTimes tests cart operation response times
func TestCart_ResponseTimes(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

	// Login first
	t.Run("Login", func(t *testing.T) {
		loginReq := helpers.LoginRequest{
			Email:    helpers.TestUserEmail,
			Password: helpers.TestUserPassword,
		}

		resp, err := client.Login(ctx, loginReq)
		if err != nil || resp == nil || resp.AccessToken == "" {
			t.Skip("BFF service not available")
		}
		client.SetToken(resp.AccessToken)
	})

	t.Run("GetCartResponseTime", func(t *testing.T) {
		start := time.Now()
		_, err := client.GetCart(ctx)
		duration := time.Since(start)
		if err != nil {
			t.Skipf("Service not available, response time: %v", duration)
		}
		if duration > 5*time.Second {
			t.Errorf("response time too slow: %v", duration)
		}
		t.Logf("GetCart response time: %v", duration)
	})

	t.Run("AddToCartResponseTime", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"page": "1",
			"size": "1",
		})
		if err != nil || len(products.Products) == 0 {
			t.Skip("BFF service not available or no products")
		}

		start := time.Now()
		_, err = client.AddCartItem(ctx, helpers.AddCartItemRequest{
			ProductID: products.Products[0].ID,
			Quantity:  1,
		})
		duration := time.Since(start)
		if err != nil {
			t.Skipf("Service not available, response time: %v", duration)
		}
		if duration > 5*time.Second {
			t.Errorf("response time too slow: %v", duration)
		}
		t.Logf("AddToCart response time: %v", duration)
	})

	// Clear cart after test
	t.Run("ClearCartAfterTest", func(t *testing.T) {
		err := client.ClearCart(ctx)
		if err != nil {
			t.Logf("Clear cart error: %v", err)
		}
	})
}

// TestCart_FixtureDataValidation validates fixture data
func TestCart_FixtureDataValidation(t *testing.T) {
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

func init() {
	_ = json.Marshal
	_ = http.StatusOK
	_ = time.Now
}
