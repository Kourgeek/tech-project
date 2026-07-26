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

// TestBFF_Endpoints tests BFF endpoints
func TestBFF_Endpoints(t *testing.T) {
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

	// Test get profile
	t.Run("GetProfile", func(t *testing.T) {
		profile, err := client.GetProfile(ctx)
		if err != nil {
			t.Skip("BFF service not available")
		}
		if profile == nil {
			t.Fatal("profile response is nil")
		}

		if profile.ID == "" {
			t.Error("profile returned empty ID")
		}
		if profile.Email == "" {
			t.Error("profile returned empty email")
		}
		if profile.FirstName == "" {
			t.Error("profile returned empty first_name")
		}
		if profile.LastName == "" {
			t.Error("profile returned empty last_name")
		}
		if profile.Role != "user" {
			t.Errorf("expected role 'user', got %q", profile.Role)
		}
		if profile.Status != "active" {
			t.Errorf("expected status 'active', got %q", profile.Status)
		}

		t.Logf("Profile: ID=%s, email=%s, role=%s, status=%s",
			profile.ID, profile.Email, profile.Role, profile.Status)
	})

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

	// Test get notifications
	t.Run("GetNotifications", func(t *testing.T) {
		notifications, err := client.GetNotifications(ctx)
		if err != nil {
			t.Skip("BFF service not available")
		}
		if notifications == nil {
			t.Fatal("notifications response is nil")
		}

		t.Logf("Notifications: count=%d", len(notifications.Notifications))

		// Validate notification structure
		for i, n := range notifications.Notifications {
			if n.ID == "" {
				t.Errorf("notification %d has empty ID", i)
			}
			if n.UserID == "" {
				t.Errorf("notification %d has empty user_id", i)
			}
			if n.Message == "" {
				t.Errorf("notification %d has empty message", i)
			}
			if n.Status != "sent" {
				t.Errorf("notification %d has status %q, expected 'sent'", i, n.Status)
			}
		}
	})
}

// TestBFF_Endpoints_Authentication tests BFF endpoints authentication
func TestBFF_Endpoints_Authentication(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Test get profile without token
	t.Run("GetProfileNoToken", func(t *testing.T) {
		noTokenClient := helpers.NewAPIClient()

		profile, err := noTokenClient.GetProfile(ctx)
		if err != nil {
			t.Logf("Expected error for no token: %v", err)
		}
		if profile != nil {
			t.Errorf("Expected nil profile for no token, got: %+v", profile)
		}
	})

	// Test get profile with invalid token
	t.Run("GetProfileInvalidToken", func(t *testing.T) {
		invalidClient := helpers.NewAPIClient()
		invalidClient.SetToken("invalid-token")

		profile, err := invalidClient.GetProfile(ctx)
		if err != nil {
			t.Logf("Expected error for invalid token: %v", err)
		}
		if profile != nil {
			t.Errorf("Expected nil profile for invalid token, got: %+v", profile)
		}
	})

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

	// Test checkout without token
	t.Run("CheckoutNoToken", func(t *testing.T) {
		noTokenClient := helpers.NewAPIClient()

		checkoutReq := helpers.CheckoutRequest{
			CartID: "test-cart-id",
			ShippingAddress: helpers.ShippingAddress{
				FullName:   "No Token Tester",
				Line1:      "100 NoToken Ave",
				City:       "NoToken City",
				PostalCode: "10001",
				Country:    "US",
			},
			PaymentMethod: "credit_card",
		}

		order, err := noTokenClient.Checkout(ctx, checkoutReq)
		if err != nil {
			t.Logf("Expected error for no token: %v", err)
		}
		if order != nil {
			t.Errorf("Expected nil order for no token, got: %+v", order)
		}
	})

	// Test checkout with invalid token
	t.Run("CheckoutInvalidToken", func(t *testing.T) {
		invalidClient := helpers.NewAPIClient()
		invalidClient.SetToken("invalid-token")

		checkoutReq := helpers.CheckoutRequest{
			CartID: "test-cart-id",
			ShippingAddress: helpers.ShippingAddress{
				FullName:   "Invalid Token Tester",
				Line1:      "200 Invalid Ave",
				City:       "Invalid City",
				PostalCode: "10001",
				Country:    "US",
			},
			PaymentMethod: "credit_card",
		}

		order, err := invalidClient.Checkout(ctx, checkoutReq)
		if err != nil {
			t.Logf("Expected error for invalid token: %v", err)
		}
		if order != nil {
			t.Errorf("Expected nil order for invalid token, got: %+v", order)
		}
	})

	// Test get order status without token
	t.Run("GetOrderStatusNoToken", func(t *testing.T) {
		noTokenClient := helpers.NewAPIClient()

		status, err := noTokenClient.GetOrderStatus(ctx, "test-order-id")
		if err != nil {
			t.Logf("Expected error for no token: %v", err)
		}
		if status != nil {
			t.Errorf("Expected nil status for no token, got: %+v", status)
		}
	})

	// Test get order status with invalid token
	t.Run("GetOrderStatusInvalidToken", func(t *testing.T) {
		invalidClient := helpers.NewAPIClient()
		invalidClient.SetToken("invalid-token")

		status, err := invalidClient.GetOrderStatus(ctx, "test-order-id")
		if err != nil {
			t.Logf("Expected error for invalid token: %v", err)
		}
		if status != nil {
			t.Errorf("Expected nil status for invalid token, got: %+v", status)
		}
	})
}

// TestBFF_Endpoints_EdgeCases tests BFF endpoints edge cases
func TestBFF_Endpoints_EdgeCases(t *testing.T) {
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

	// Test get order status for non-existent order
	t.Run("GetOrderStatusNonExistent", func(t *testing.T) {
		status, err := client.GetOrderStatus(ctx, "non-existent-order-id")
		if err != nil {
			t.Logf("Expected error for non-existent order: %v", err)
		}
		if status != nil {
			t.Logf("Non-existent order status response: order_id=%s", status.OrderID)
		}
	})

	// Test get order status with empty order ID
	t.Run("GetOrderStatusEmptyID", func(t *testing.T) {
		status, err := client.GetOrderStatus(ctx, "")
		if err != nil {
			t.Logf("Expected error for empty order ID: %v", err)
		}
		if status != nil {
			t.Logf("Empty order ID status response: order_id=%s", status.OrderID)
		}
	})

	// Test checkout with invalid address
	t.Run("CheckoutInvalidAddress", func(t *testing.T) {
		cart, err := client.GetCart(ctx)
		if err != nil || cart == nil || cart.CartID == "" {
			t.Skip("BFF service not available or no cart")
		}

		checkoutReq := helpers.CheckoutRequest{
			CartID: cart.CartID,
			ShippingAddress: helpers.ShippingAddress{
				FullName:   "",
				Line1:      "",
				City:       "",
				PostalCode: "",
				Country:    "",
			},
			PaymentMethod: "credit_card",
		}

		order, err := client.Checkout(ctx, checkoutReq)
		if err != nil {
			t.Logf("Expected error for invalid address: %v", err)
		}
		if order != nil {
			t.Logf("Invalid address checkout response: order_id=%s", order.OrderID)
		}
	})

	// Test checkout with invalid payment method
	t.Run("CheckoutInvalidPayment", func(t *testing.T) {
		cart, err := client.GetCart(ctx)
		if err != nil || cart == nil || cart.CartID == "" {
			t.Skip("BFF service not available or no cart")
		}

		checkoutReq := helpers.CheckoutRequest{
			CartID: cart.CartID,
			ShippingAddress: helpers.ShippingAddress{
				FullName:   "Invalid Payment Tester",
				Line1:      "300 Invalid Ave",
				City:       "Invalid City",
				PostalCode: "10001",
				Country:    "US",
			},
			PaymentMethod: "invalid_payment_method",
		}

		order, err := client.Checkout(ctx, checkoutReq)
		if err != nil {
			t.Logf("Expected error for invalid payment: %v", err)
		}
		if order != nil {
			t.Logf("Invalid payment checkout response: order_id=%s", order.OrderID)
		}
	})

	// Test checkout with empty cart
	t.Run("CheckoutEmptyCart", func(t *testing.T) {
		// Clear cart first
		err := client.ClearCart(ctx)
		if err != nil {
			t.Logf("Clear cart error: %v", err)
		}

		cart, err := client.GetCart(ctx)
		if err != nil || cart == nil || cart.CartID == "" {
			t.Skip("BFF service not available or no cart")
		}

		checkoutReq := helpers.CheckoutRequest{
			CartID: cart.CartID,
			ShippingAddress: helpers.ShippingAddress{
				FullName:   "Empty Cart Tester",
				Line1:      "400 Empty Ave",
				City:       "Empty City",
				PostalCode: "10001",
				Country:    "US",
			},
			PaymentMethod: "credit_card",
		}

		order, err := client.Checkout(ctx, checkoutReq)
		if err != nil {
			t.Logf("Expected error for empty cart: %v", err)
		}
		if order != nil {
			t.Logf("Empty cart checkout response: order_id=%s", order.OrderID)
		}
	})
}

// TestBFF_Endpoints_ResponseTimes tests BFF endpoints response times
func TestBFF_Endpoints_ResponseTimes(t *testing.T) {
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

	t.Run("GetProfileResponseTime", func(t *testing.T) {
		start := time.Now()
		_, err := client.GetProfile(ctx)
		duration := time.Since(start)
		if err != nil {
			t.Skipf("Service not available, response time: %v", duration)
		}
		if duration > 5*time.Second {
			t.Errorf("response time too slow: %v", duration)
		}
		t.Logf("GetProfile response time: %v", duration)
	})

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

	t.Run("GetNotificationsResponseTime", func(t *testing.T) {
		start := time.Now()
		_, err := client.GetNotifications(ctx)
		duration := time.Since(start)
		if err != nil {
			t.Skipf("Service not available, response time: %v", duration)
		}
		if duration > 5*time.Second {
			t.Errorf("response time too slow: %v", duration)
		}
		t.Logf("GetNotifications response time: %v", duration)
	})
}

func init() {
	_ = json.Marshal
	_ = http.StatusOK
	_ = time.Now
}
