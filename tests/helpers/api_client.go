package helpers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	DefaultBaseURL = "http://localhost:8085"
	DefaultTimeout = 30 * time.Second
)

type APIClient struct {
	BaseURL    string
	HTTPClient *http.Client
	Token      string
}

func NewAPIClient() *APIClient {
	return &APIClient{
		BaseURL: DefaultBaseURL,
		HTTPClient: &http.Client{
			Timeout: DefaultTimeout,
		},
	}
}

func (c *APIClient) SetBaseURL(url string) {
	c.BaseURL = url
}

func (c *APIClient) SetToken(token string) {
	c.Token = token
}

func (c *APIClient) doRequest(ctx context.Context, method, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	url := c.BaseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

func (c *APIClient) Get(ctx context.Context, path string) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodGet, path, nil, nil)
}

func (c *APIClient) Post(ctx context.Context, path string, body interface{}) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodPost, path, body, nil)
}

func (c *APIClient) Put(ctx context.Context, path string, body interface{}) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodPut, path, body, nil)
}

func (c *APIClient) Delete(ctx context.Context, path string) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodDelete, path, nil, nil)
}

func ReadBody(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func ParseBody[T any](resp *http.Response) (*T, error) {
	defer resp.Body.Close()
	var result T
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	if len(data) == 0 {
		return &result, nil
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %s, body: %s, error: %w", string(data), string(data), err)
	}
	return &result, nil
}

type RegistrationRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
}

type RegistrationResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
	Role      string `json:"role"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

type Product struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Price       float64                `json:"price"`
	Currency    string                 `json:"currency"`
	Category    string                 `json:"category"`
	Brand       string                 `json:"brand"`
	SellerID    string                 `json:"seller_id"`
	SKU         string                 `json:"sku"`
	IsActive    bool                   `json:"is_active"`
	StockQty    int                    `json:"stock_quantity"`
	Images      []string               `json:"images"`
	Attributes  map[string]interface{} `json:"attributes"`
}

type ProductsResponse struct {
	Products   []Product `json:"products"`
	Pagination struct {
		Page       int `json:"page"`
		PageSize   int `json:"page_size"`
		Total      int `json:"total"`
		TotalPages int `json:"total_pages"`
	} `json:"pagination"`
}

type CartItem struct {
	ProductID  string  `json:"product_id"`
	UserID     string  `json:"user_id"`
	Quantity   int32   `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
	TotalPrice float64 `json:"total_price"`
	IsAvailable bool   `json:"is_available"`
}

type CartResponse struct {
	CartID        string     `json:"cart_id"`
	UserID        string     `json:"user_id"`
	Items         []CartItem `json:"items"`
	Subtotal      float64    `json:"subtotal"`
	ShippingCost  float64    `json:"shipping_cost"`
	Total         float64    `json:"total"`
	Currency      string     `json:"currency"`
}

type AddCartItemRequest struct {
	ProductID string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
}

type ShippingAddress struct {
	FullName   string `json:"full_name"`
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
	Phone      string `json:"phone"`
}

type CheckoutRequest struct {
	CartID          string           `json:"cart_id"`
	ShippingAddress ShippingAddress  `json:"shipping_address"`
	PaymentMethod   string           `json:"payment_method"`
}

type OrderResponse struct {
	OrderID      string  `json:"order_id"`
	UserID       string  `json:"user_id"`
	Status       string  `json:"status"`
	TotalAmount  float64 `json:"total_amount"`
	Currency     string  `json:"currency"`
	CreatedAt    int64   `json:"created_at"`
}

type OrderStatusResponse struct {
	OrderID            string `json:"order_id"`
	UserID             string `json:"user_id"`
	Status             string `json:"status"`
	TrackingNumber     string `json:"tracking_number"`
	EstimatedDelivery  string `json:"estimated_delivery"`
	UpdatedAt          int64  `json:"updated_at"`
}

type OrdersResponse struct {
	Orders     []OrderResponse `json:"orders"`
	Pagination struct {
		Page       int `json:"page"`
		PageSize   int `json:"page_size"`
		Total      int `json:"total"`
		TotalPages int `json:"total_pages"`
	} `json:"pagination"`
}

type Notification struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	IsRead    bool   `json:"is_read"`
	CreatedAt string `json:"created_at"`
}

type NotificationsResponse struct {
	Notifications []Notification `json:"notifications"`
}

type HealthResponse struct {
	Status string `json:"status"`
}

func (c *APIClient) GetHealth(ctx context.Context) (*HealthResponse, error) {
	resp, err := c.Get(ctx, "/health")
	if err != nil {
		return nil, err
	}
	return ParseBody[HealthResponse](resp)
}

func (c *APIClient) Register(ctx context.Context, req RegistrationRequest) (*RegistrationResponse, error) {
	resp, err := c.Post(ctx, "/api/v1/auth/register", req)
	if err != nil {
		return nil, err
	}
	return ParseBody[RegistrationResponse](resp)
}

func (c *APIClient) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	resp, err := c.Post(ctx, "/api/v1/auth/login", req)
	if err != nil {
		return nil, err
	}
	return ParseBody[LoginResponse](resp)
}

func (c *APIClient) GetProducts(ctx context.Context, params map[string]string) (*ProductsResponse, error) {
	query := ""
	for k, v := range params {
		if query != "" {
			query += "&"
		}
		query += k + "=" + v
	}
	path := "/api/v1/products"
	if query != "" {
		path += "?" + query
	}
	resp, err := c.Get(ctx, path)
	if err != nil {
		return nil, err
	}
	return ParseBody[ProductsResponse](resp)
}

func (c *APIClient) GetProduct(ctx context.Context, id string) (map[string]interface{}, error) {
	resp, err := c.Get(ctx, "/api/v1/products/"+id)
	if err != nil {
		return nil, err
	}
	return ParseBody[map[string]interface{}](resp)
}

func (c *APIClient) GetCart(ctx context.Context) (*CartResponse, error) {
	resp, err := c.Get(ctx, "/api/v1/cart")
	if err != nil {
		return nil, err
	}
	return ParseBody[CartResponse](resp)
}

func (c *APIClient) AddCartItem(ctx context.Context, req AddCartItemRequest) (*CartItem, error) {
	resp, err := c.Post(ctx, "/api/v1/cart/items", req)
	if err != nil {
		return nil, err
	}
	return ParseBody[CartItem](resp)
}

func (c *APIClient) Checkout(ctx context.Context, req CheckoutRequest) (*OrderResponse, error) {
	resp, err := c.Post(ctx, "/api/v1/orders", req)
	if err != nil {
		return nil, err
	}
	return ParseBody[OrderResponse](resp)
}

func (c *APIClient) GetOrders(ctx context.Context, page int, size int, status string) (*OrdersResponse, error) {
	query := ""
	if page > 0 {
		query += "page=" + fmt.Sprintf("%d", page)
	}
	if size > 0 {
		if query != "" {
			query += "&"
		}
		query += "size=" + fmt.Sprintf("%d", size)
	}
	if status != "" {
		if query != "" {
			query += "&"
		}
		query += "status=" + status
	}
	path := "/api/v1/orders"
	if query != "" {
		path += "?" + query
	}
	resp, err := c.Get(ctx, path)
	if err != nil {
		return nil, err
	}
	return ParseBody[OrdersResponse](resp)
}

func (c *APIClient) GetOrderStatus(ctx context.Context, orderID string) (*OrderStatusResponse, error) {
	resp, err := c.Get(ctx, "/api/v1/checkout/"+orderID+"/status")
	if err != nil {
		return nil, err
	}
	return ParseBody[OrderStatusResponse](resp)
}

func (c *APIClient) GetNotifications(ctx context.Context) (*NotificationsResponse, error) {
	resp, err := c.Get(ctx, "/api/v1/notifications")
	if err != nil {
		return nil, err
	}
	return ParseBody[NotificationsResponse](resp)
}

func (c *APIClient) GetSeller(ctx context.Context, id string) (map[string]interface{}, error) {
	resp, err := c.Get(ctx, "/api/v1/sellers/"+id)
	if err != nil {
		return nil, err
	}
	return ParseBody[map[string]interface{}](resp)
}
