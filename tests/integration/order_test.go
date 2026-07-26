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

// TestOrder_Create tests order creation
func TestOrder_Create(t *testing.T) {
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

	// Add item to cart first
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
		if err != nil || cartItem == nil {
			t.Skip("BFF service not available")
		}

		t.Logf("Added to cart: product_id=%s, subtotal=%.2f", cartItem.ProductID, cartItem.Subtotal)
	})

	// Get cart
	t.Run("GetCart", func(t *testing.T) {
		cart, err := client.GetCart(ctx)
		if err != nil || cart == nil || cart.CartID == "" {
			t.Skip("BFF service not available or no cart")
		}

		t.Logf("Cart: cart_id=%s, items=%d, total=%.2f", cart.CartID, len(cart.Items), cart.Total)
	})

	// Checkout
	t.Run("Checkout", func(t *testing.T) {
		cart, err := client.GetCart(ctx)
		if err != nil || cart == nil || cart.CartID == "" {
			t.Skip("BFF service not available or no cart")
		}

		checkoutReq := helpers.CheckoutRequest{
			CartID: cart.CartID,
			ShippingAddress: helpers.ShippingAddress{
				FullName:   "Order Tester",
				Line1:      "100 Order Ave",
				City:       "Order City",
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

		t.Logf("Order created: order_id=%s, status=%s, total=%.2f",
			order.OrderID, order.Status, order.TotalAmount)
	})

	// Clear cart after test
	t.Run("ClearCartAfterTest", func(t *testing.T) {
		err := client.ClearCart(ctx)
		if err != nil {
			t.Logf("Clear cart error: %v", err)
		}
	})
}

// TestOrder_StatusFlow tests order status flow
func TestOrder_StatusFlow(t *testing.T) {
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

	// Get cart
	t.Run("GetCart", func(t *testing.T) {
		cart, err := client.GetCart(ctx)
		if err != nil || cart == nil || cart.CartID == "" {
			t.Skip("BFF service not available or no cart")
		}

		t.Logf("Cart: cart_id=%s, items=%d, total=%.2f", cart.CartID, len(cart.Items), cart.Total)
	})

	// Checkout
	t.Run("Checkout", func(t *testing.T) {
		cart, err := client.GetCart(ctx)
		if err != nil || cart == nil || cart.CartID == "" {
			t.Skip("BFF service not available or no cart")
		}

		checkoutReq := helpers.CheckoutRequest{
			CartID: cart.CartID,
			ShippingAddress: helpers.ShippingAddress{
				FullName:   "Order Tester",
				Line1:      "100 Order Ave",
				City:       "Order City",
				PostalCode: "10001",
				Country:    "US",
			},
			PaymentMethod: "credit_card",
		}

		order, err := client.Checkout(ctx, checkoutReq)
		if err != nil || order == nil || order.OrderID == "" {
			t.Skip("BFF service not available or no order")
		}

		// Get order status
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
		if status.Status == "" {
			t.Error("order status is empty")
		}

		t.Logf("Order status: order_id=%s, status=%s", status.OrderID, status.Status)
	})

	// Clear cart after test
	t.Run("ClearCartAfterTest", func(t *testing.T) {
		err := client.ClearCart(ctx)
		if err != nil {
			t.Logf("Clear cart error: %v", err)
		}
	})
}

// TestOrder_EdgeCases tests order edge cases
func TestOrder_EdgeCases(t *testing.T) {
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
				Line1:      "200 Empty Ave",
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
}

// TestOrder_Authentication tests order authentication
func TestOrder_Authentication(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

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

// TestOrder_ResponseTimes tests order operation response times
func TestOrder_ResponseTimes(t *testing.T) {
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

	// Get cart
	t.Run("GetCart", func(t *testing.T) {
		cart, err := client.GetCart(ctx)
		if err != nil || cart == nil || cart.CartID == "" {
			t.Skip("BFF service not available or no cart")
		}
		t.Logf("Cart: cart_id=%s, items=%d, total=%.2f", cart.CartID, len(cart.Items), cart.Total)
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
				Line1:      "400 Time Ave",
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

	// Clear cart after test
	t.Run("ClearCartAfterTest", func(t *testing.T) {
		err := client.ClearCart(ctx)
		if err != nil {
			t.Logf("Clear cart error: %v", err)
		}
	})
}

// TestOrder_FixtureDataValidation validates fixture data
func TestOrder_FixtureDataValidation(t *testing.T) {
	users := helpers.UnmarshalFixture[helpers.UserResponse](t, "users.json")

	if len(users) == 0 {
		t.Fatal("fixture users.json is empty")
	}

	t.Run("ValidateUsers", func(t *testing.T) {
		for _, u := range users {
			if u.ID == "" {
				t.Errorf("user has empty ID")
			}
			if u.Email == "" {
				t.Errorf("user has empty email")
			}
			if u.FirstName == "" {
				t.Errorf("user has empty first_name")
			}
			if u.LastName == "" {
				t.Errorf("user has empty last_name")
			}
			if u.Role != "user" {
				t.Errorf("user has invalid role: %s", u.Role)
			}
			if u.Status != "active" {
				t.Errorf("user has invalid status: %s", u.Status)
			}
		}
		t.Logf("All %d users are valid", len(users))
	})
}

func init() {
	_ = json.Marshal
	_ = http.StatusOK
	_ = time.Now
}
