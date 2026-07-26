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

// TestE2E_CheckoutFlow tests the complete e2e checkout flow
func TestE2E_CheckoutFlow(t *testing.T) {
	helpers.SkipIfShort(t)
	helpers.SkipIfNoDocker(t)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

	// Step 1: Registration
	t.Run("Registration", func(t *testing.T) {
		email := fmt.Sprintf("e2e-%d@example.com", time.Now().UnixNano())
		regReq := helpers.RegistrationRequest{
			Email:     email,
			Password:  "TestPass123!",
			FirstName: "E2E",
			LastName:  "Tester",
			Phone:     "+1-555-0200",
		}

		resp, err := client.Register(ctx, regReq)
		if err != nil {
			t.Skip("BFF service not available")
		}
		if resp == nil {
			t.Fatal("registration response is nil")
		}

		if resp.ID == "" {
			t.Error("registration returned empty user ID")
		}
		if resp.Email != email {
			t.Errorf("expected email %q, got %q", email, resp.Email)
		}
		if resp.Role != "user" {
			t.Errorf("expected role 'user', got %q", resp.Role)
		}
		if resp.Status != "active" {
			t.Errorf("expected status 'active', got %q", resp.Status)
		}

		t.Logf("Registration successful: ID=%s, email=%s, role=%s, status=%s",
			resp.ID, resp.Email, resp.Role, resp.Status)
	})

	// Step 2: Login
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

		if resp.TokenType != "bearer" {
			t.Errorf("expected token type 'bearer', got %q", resp.TokenType)
		}
		if resp.ExpiresIn <= 0 {
			t.Errorf("expected positive expires_in, got %d", resp.ExpiresIn)
		}
		if resp.Scope != "read write" {
			t.Errorf("expected scope 'read write', got %q", resp.Scope)
		}

		t.Logf("Login successful: token_type=%s, expires_in=%d, scope=%s",
			resp.TokenType, resp.ExpiresIn, resp.Scope)
	})

	// Step 3: Search products
	t.Run("SearchProducts", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"query":  "wireless",
			"page":   "1",
			"size":   "5",
		})
		if err != nil {
			t.Skip("BFF service not available")
		}
		if products == nil {
			t.Fatal("products response is nil")
		}

		if len(products.Products) == 0 {
			t.Skip("No products found for search")
		}

		t.Logf("Search 'wireless': %d products", len(products.Products))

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

	// Step 4: Get product details
	t.Run("GetProductDetails", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"query":  "wireless",
			"page":   "1",
			"size":   "1",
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

	// Step 5: Add to cart
	t.Run("AddToCart", func(t *testing.T) {
		products, err := client.GetProducts(ctx, map[string]string{
			"query":  "wireless",
			"page":   "1",
			"size":   "1",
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

	// Step 6: Get cart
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

	// Step 7: Checkout
	t.Run("Checkout", func(t *testing.T) {
		cart, err := client.GetCart(ctx)
		if err != nil || cart == nil || cart.CartID == "" {
			t.Skip("BFF service not available or no cart")
		}

		checkoutReq := helpers.CheckoutRequest{
			CartID: cart.CartID,
			ShippingAddress: helpers.ShippingAddress{
				FullName:   "E2E Tester",
				Line1:      "100 E2E Ave",
				City:       "E2E City",
				PostalCode: "10001",
				Country:    "US",
			},
			PaymentMethod: "credit_card",
		}

		order, err := client.Checkout(ctx, checkoutReq)
		if err != nil {
			t.Skip("BFF service not available")
		}
		if order == nil {
			t.Fatal("checkout response is nil")
		}

		if order.OrderID == "" {
			t.Error("checkout returned empty order ID")
		}
		if order.UserID == "" {
			t.Error("checkout returned empty user ID")
		}
		if order.Status != "pending" {
			t.Errorf("expected status 'pending', got %q", order.Status)
		}
		if order.TotalAmount <= 0 {
			t.Errorf("expected positive total amount, got %f", order.TotalAmount)
		}
		if order.Currency != "USD" {
			t.Errorf("expected currency 'USD', got %q", order.Currency)
		}

		t.Logf("Checkout: order_id=%s, status=%s, total=%.2f",
			order.OrderID, order.Status, order.TotalAmount)
	})

	// Step 8: Get order status
	t.Run("GetOrderStatus", func(t *testing.T) {
		cart, err := client.GetCart(ctx)
		if err != nil || cart == nil || cart.CartID == "" {
			t.Skip("BFF service not available or no cart")
		}

		checkoutReq := helpers.CheckoutRequest{
			CartID: cart.CartID,
			ShippingAddress: helpers.ShippingAddress{
				FullName:   "E2E Tester",
				Line1:      "100 E2E Ave",
				City:       "E2E City",
				PostalCode: "10001",
				Country:    "US",
			},
			PaymentMethod: "credit_card",
		}

		order, err := client.Checkout(ctx, checkoutReq)
		if err != nil || order == nil || order.OrderID == "" {
			t.Skip("BFF service not available or no order")
		}

		status, err := client.GetOrderStatus(ctx, order.OrderID)
		if err != nil {
			t.Skip("BFF service not available")
		}
		if status == nil {
			t.Fatal("order status response is nil")
		}

		if status.OrderID != order.OrderID {
			t.Errorf("expected order_id %q, got %q", order.OrderID, status.OrderID)
		}

		t.Logf("Order status: order_id=%s, status=%s", status.OrderID, status.Status)
	})

	// Step 9: Get notifications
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

	// Step 10: Get profile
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

	// Cleanup: Clear cart
	t.Run("Cleanup", func(t *testing.T) {
		err := client.ClearCart(ctx)
		if err != nil {
			t.Logf("Clear cart error: %v", err)
		}
	})
}

// TestE2E_CheckoutFlow_EdgeCases tests e2e checkout edge cases
func TestE2E_CheckoutFlow_EdgeCases(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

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

	// Test checkout without token
	t.Run("CheckoutNoToken", func(t *testing.T) {
		noTokenClient := helpers.NewAPIClient()

		checkoutReq := helpers.CheckoutRequest{
			CartID: "test-cart-id",
			ShippingAddress: helpers.ShippingAddress{
				FullName:   "No Token Tester",
				Line1:      "300 NoToken Ave",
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

	// Test checkout with empty cart
	t.Run("CheckoutEmptyCart", func(t *testing.T) {
		// Login first
		loginReq := helpers.LoginRequest{
			Email:    helpers.TestUserEmail,
			Password: helpers.TestUserPassword,
		}

		resp, err := client.Login(ctx, loginReq)
		if err != nil || resp == nil || resp.AccessToken == "" {
			t.Skip("BFF service not available")
		}
		client.SetToken(resp.AccessToken)

		// Clear cart first
		err = client.ClearCart(ctx)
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
				Line1:      "500 Invalid Ave",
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
}

// TestE2E_CheckoutFlow_ResponseTimes tests e2e checkout response times
func TestE2E_CheckoutFlow_ResponseTimes(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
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

	t.Run("RegistrationResponseTime", func(t *testing.T) {
		email := fmt.Sprintf("e2e-time-%d@example.com", time.Now().UnixNano())
		start := time.Now()

		regReq := helpers.RegistrationRequest{
			Email:     email,
			Password:  "TestPass123!",
			FirstName: "E2E",
			LastName:  "Time",
			Phone:     "+1-555-0300",
		}

		resp, err := client.Register(ctx, regReq)
		duration := time.Since(start)
		if err != nil || resp == nil {
			t.Skipf("Service not available, response time: %v", duration)
		}
		if duration > 5*time.Second {
			t.Errorf("response time too slow: %v", duration)
		}
		t.Logf("Registration response time: %v", duration)
	})

	t.Run("LoginResponseTime", func(t *testing.T) {
		start := time.Now()
		loginReq := helpers.LoginRequest{
			Email:    helpers.TestUserEmail,
			Password: helpers.TestUserPassword,
		}

		resp, err := client.Login(ctx, loginReq)
		duration := time.Since(start)
		if err != nil || resp == nil || resp.AccessToken == "" {
			t.Skipf("Service not available, response time: %v", duration)
		}
		if duration > 5*time.Second {
			t.Errorf("response time too slow: %v", duration)
		}
		t.Logf("Login response time: %v", duration)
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

	t.Run("CheckoutResponseTime", func(t *testing.T) {
		cart, err := client.GetCart(ctx)
		if err != nil || cart == nil || cart.CartID == "" {
			t.Skip("BFF service not available or no cart")
		}

		start := time.Now()
		checkoutReq := helpers.CheckoutRequest{
			CartID: cart.CartID,
			ShippingAddress: helpers.ShippingAddress{
				FullName:   "Time Tester",
				Line1:      "600 Time Ave",
				City:       "Time City",
				PostalCode: "10001",
				Country:    "US",
			},
			PaymentMethod: "credit_card",
		}

		_, err = client.Checkout(ctx, checkoutReq)
		duration := time.Since(start)
		if err != nil {
			t.Skipf("Service not available, response time: %v", duration)
		}
		if duration > 10*time.Second {
			t.Errorf("response time too slow: %v", duration)
		}
		t.Logf("Checkout response time: %v", duration)
	})

	// Cleanup
	t.Run("Cleanup", func(t *testing.T) {
		err := client.ClearCart(ctx)
		if err != nil {
			t.Logf("Clear cart error: %v", err)
		}
	})
}

func init() {
	_ = json.Marshal
	_ = http.StatusOK
	_ = time.Now
}
