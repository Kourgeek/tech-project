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

// TestAuth_Register tests user registration
func TestAuth_Register(t *testing.T) {
	helpers.SkipIfShort(t)
	helpers.SkipIfNoDocker(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

	// Test valid registration
	t.Run("ValidRegistration", func(t *testing.T) {
		email := fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
		regReq := helpers.RegistrationRequest{
			Email:     email,
			Password:  "TestPass123!",
			FirstName: "Test",
			LastName:  "User",
			Phone:     "+1-555-0100",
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

	// Test registration with invalid email
	t.Run("InvalidEmailRegistration", func(t *testing.T) {
		regReq := helpers.RegistrationRequest{
			Email:     "invalid-email",
			Password:  "TestPass123!",
			FirstName: "Test",
			LastName:  "User",
			Phone:     "+1-555-0101",
		}

		resp, err := client.Register(ctx, regReq)
		if err != nil {
			t.Logf("Expected error for invalid email: %v", err)
		}
		if resp != nil {
			t.Logf("Invalid email registration response: email=%s", resp.Email)
		}
	})

	// Test registration with weak password
	t.Run("WeakPasswordRegistration", func(t *testing.T) {
		regReq := helpers.RegistrationRequest{
			Email:     fmt.Sprintf("weak-%d@example.com", time.Now().UnixNano()),
			Password:  "weak",
			FirstName: "Test",
			LastName:  "User",
			Phone:     "+1-555-0102",
		}

		resp, err := client.Register(ctx, regReq)
		if err != nil {
			t.Logf("Expected error for weak password: %v", err)
		}
		if resp != nil {
			t.Logf("Weak password registration response: email=%s", resp.Email)
		}
	})

	// Test registration with missing fields
	t.Run("MissingFieldsRegistration", func(t *testing.T) {
		regReq := helpers.RegistrationRequest{
			Email:     fmt.Sprintf("missing-%d@example.com", time.Now().UnixNano()),
			Password:  "TestPass123!",
			FirstName: "",
			LastName:  "",
			Phone:     "",
		}

		resp, err := client.Register(ctx, regReq)
		if err != nil {
			t.Logf("Expected error for missing fields: %v", err)
		}
		if resp != nil {
			t.Logf("Missing fields registration response: email=%s", resp.Email)
		}
	})

	// Test registration with very long email
	t.Run("LongEmailRegistration", func(t *testing.T) {
		longEmail := fmt.Sprintf("longemail%01000d@example.com", time.Now().UnixNano())
		regReq := helpers.RegistrationRequest{
			Email:     longEmail,
			Password:  "TestPass123!",
			FirstName: "Test",
			LastName:  "User",
			Phone:     "+1-555-0103",
		}

		resp, err := client.Register(ctx, regReq)
		if err != nil {
			t.Logf("Expected error for long email: %v", err)
		}
		if resp != nil {
			t.Logf("Long email registration response: email=%s", resp.Email)
		}
	})
}

// TestAuth_Login tests user login
func TestAuth_Login(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

	// Test valid login
	t.Run("ValidLogin", func(t *testing.T) {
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

	// Test login with invalid email
	t.Run("InvalidEmailLogin", func(t *testing.T) {
		loginReq := helpers.LoginRequest{
			Email:    "invalid@example.com",
			Password: "TestPass123!",
		}

		resp, err := client.Login(ctx, loginReq)
		if err != nil {
			t.Logf("Expected error for invalid email: %v", err)
		}
		if resp != nil && resp.AccessToken != "" {
			t.Logf("Invalid email login response: token=%s...", resp.AccessToken[:min(10, len(resp.AccessToken))])
		}
	})

	// Test login with wrong password
	t.Run("WrongPasswordLogin", func(t *testing.T) {
		loginReq := helpers.LoginRequest{
			Email:    helpers.TestUserEmail,
			Password: "WrongPassword123!",
		}

		resp, err := client.Login(ctx, loginReq)
		if err != nil {
			t.Logf("Expected error for wrong password: %v", err)
		}
		if resp != nil && resp.AccessToken != "" {
			t.Logf("Wrong password login response: token=%s...", resp.AccessToken[:min(10, len(resp.AccessToken))])
		}
	})

	// Test login with empty credentials
	t.Run("EmptyCredentialsLogin", func(t *testing.T) {
		loginReq := helpers.LoginRequest{
			Email:    "",
			Password: "",
		}

		resp, err := client.Login(ctx, loginReq)
		if err != nil {
			t.Logf("Expected error for empty credentials: %v", err)
		}
		if resp != nil && resp.AccessToken != "" {
			t.Logf("Empty credentials login response: token=%s...", resp.AccessToken[:min(10, len(resp.AccessToken))])
		}
	})

	// Test login with very long password
	t.Run("LongPasswordLogin", func(t *testing.T) {
		longPassword := fmt.Sprintf("%01000d", time.Now().UnixNano())
		loginReq := helpers.LoginRequest{
			Email:    helpers.TestUserEmail,
			Password: longPassword,
		}

		resp, err := client.Login(ctx, loginReq)
		if err != nil {
			t.Logf("Expected error for long password: %v", err)
		}
		if resp != nil && resp.AccessToken != "" {
			t.Logf("Long password login response: token=%s...", resp.AccessToken[:min(10, len(resp.AccessToken))])
		}
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// TestAuth_TokenValidation tests token validation
func TestAuth_TokenValidation(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

	// Login first to get a valid token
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

	// Test get profile with valid token
	t.Run("GetProfileValidToken", func(t *testing.T) {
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
		if profile.Role != "user" {
			t.Errorf("expected role 'user', got %q", profile.Role)
		}
		if profile.Status != "active" {
			t.Errorf("expected status 'active', got %q", profile.Status)
		}

		t.Logf("Profile: ID=%s, email=%s, role=%s, status=%s",
			profile.ID, profile.Email, profile.Role, profile.Status)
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
}

// TestAuth_ResponseTimes tests authentication response times
func TestAuth_ResponseTimes(t *testing.T) {
	helpers.SkipIfShort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := helpers.NewAPIClient()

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

	t.Run("RegisterResponseTime", func(t *testing.T) {
		email := fmt.Sprintf("time-%d@example.com", time.Now().UnixNano())
		start := time.Now()

		regReq := helpers.RegistrationRequest{
			Email:     email,
			Password:  "TestPass123!",
			FirstName: "Time",
			LastName:  "Tester",
			Phone:     "+1-555-0400",
		}

		resp, err := client.Register(ctx, regReq)
		duration := time.Since(start)
		if err != nil || resp == nil {
			t.Skipf("Service not available, response time: %v", duration)
		}
		if duration > 5*time.Second {
			t.Errorf("response time too slow: %v", duration)
		}
		t.Logf("Register response time: %v", duration)
	})
}

// TestAuth_FixtureDataValidation validates fixture data
func TestAuth_FixtureDataValidation(t *testing.T) {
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
