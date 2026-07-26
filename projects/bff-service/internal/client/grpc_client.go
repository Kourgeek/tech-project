package client

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// GRPCClient manages gRPC connections to downstream services.
type GRPCClient struct {
	catalogConn     *grpc.ClientConn
	authConn        *grpc.ClientConn
	cartConn        *grpc.ClientConn
	orderConn       *grpc.ClientConn
	paymentConn     *grpc.ClientConn
	userConn        *grpc.ClientConn
	sellerConn      *grpc.ClientConn
	searchConn      *grpc.ClientConn
	notificationConn *grpc.ClientConn
}

// ServiceClient provides typed access to each downstream service.
type ServiceClient struct {
	Catalog      CatalogClient
	Auth         AuthClient
	Cart         CartClient
	Order        OrderClient
	Payment      PaymentClient
	User         UserClient
	Seller       SellerClient
	Search       SearchClient
	Notification NotificationClient
}

// CatalogClient interface for Catalog Service gRPC calls.
type CatalogClient interface {
	GetProduct(ctx context.Context, id string) (*Product, error)
	GetProducts(ctx context.Context, req *CatalogQuery) ([]*Product, error)
}

// AuthClient interface for Auth Service gRPC calls.
type AuthClient interface {
	Login(ctx context.Context, email, password string) (*AuthToken, error)
	Register(ctx context.Context, req *RegisterRequest) (*UserBasic, error)
	ValidateToken(ctx context.Context, token string) (*UserBasic, error)
}

// CartClient interface for Cart Service gRPC calls.
type CartClient interface {
	GetCart(ctx context.Context, userID string) (*Cart, error)
	AddItem(ctx context.Context, req *CartAddItemRequest) (*Cart, error)
}

// OrderClient interface for Order Service gRPC calls.
type OrderClient interface {
	CreateOrder(ctx context.Context, req *CheckoutRequest) (*Order, error)
	GetOrder(ctx context.Context, orderID string) (*Order, error)
	GetUserOrders(ctx context.Context, userID string, page, pageSize int) ([]*Order, int64, error)
}

// PaymentClient interface for Payment Service gRPC calls.
type PaymentClient interface {
	CreatePayment(ctx context.Context, req *PaymentRequest) (*PaymentResult, error)
}

// UserClient interface for User Service gRPC calls.
type UserClient interface {
	GetProfile(ctx context.Context, userID string) (*UserProfile, error)
}

// SellerClient interface for Seller Service gRPC calls.
type SellerClient interface {
	GetProfile(ctx context.Context, sellerID string) (*SellerProfile, error)
	GetProducts(ctx context.Context, sellerID string, page, pageSize int) ([]*Product, error)
}

// SearchClient interface for Search Service gRPC calls.
type SearchClient interface {
	Search(ctx context.Context, query string) ([]*Product, error)
}

// NotificationClient interface for Notification Service gRPC calls.
type NotificationClient interface {
	GetNotifications(ctx context.Context, userID string, page, pageSize int, unreadOnly bool) ([]*Notification, int32, error)
}

// ==================== Data Models ====================

type Product struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Description string   `json:"description"`
	Price      float32   `json:"price"`
	Currency   string    `json:"currency"`
	Category   string    `json:"category"`
	Brand      string    `json:"brand"`
	Quantity   int32     `json:"quantity"`
	ImageURL   string    `json:"image_url"`
	AvgRating  float32   `json:"avg_rating"`
	ReviewCount int32    `json:"review_count"`
	SellerID   string    `json:"seller_id"`
	SellerName string    `json:"seller_name"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  int64     `json:"created_at"`
}

type AuthToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int32  `json:"expires_in"`
}

type RegisterRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
}

type UserBasic struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
	Role      string `json:"role"`
}

type Cart struct {
	CartID     string     `json:"cart_id"`
	UserID     string     `json:"user_id"`
	Items      []*CartItem `json:"items"`
	Subtotal   float32    `json:"subtotal"`
	Shipping   float32    `json:"shipping_cost"`
	Total      float32    `json:"total"`
	Currency   string     `json:"currency"`
}

type CartItem struct {
	ID         string  `json:"id"`
	ProductID  string  `json:"product_id"`
	ProductName string `json:"product_name"`
	SKU        string  `json:"sku"`
	Quantity   int32   `json:"quantity"`
	UnitPrice  float32 `json:"unit_price"`
	TotalPrice float32 `json:"total_price"`
	ImageURL   string  `json:"image_url"`
	IsAvailable bool   `json:"is_available"`
}

type CartAddItemRequest struct {
	UserID    string `json:"user_id"`
	ProductID string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
}

type CheckoutRequest struct {
	UserID          string           `json:"user_id"`
	CartID          string           `json:"cart_id"`
	ShippingAddress *ShippingAddress `json:"shipping_address"`
	PaymentMethod   string           `json:"payment_method"`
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

type Order struct {
	ID              string         `json:"id"`
	UserID          string         `json:"user_id"`
	Status          string         `json:"status"`
	TotalAmount     float32        `json:"total_amount"`
	Currency        string         `json:"currency"`
	Items           []*OrderItem   `json:"items"`
	ShippingAddress *ShippingAddress `json:"shipping_address"`
	PaymentMethod   string         `json:"payment_method"`
	TrackingNumber  string         `json:"tracking_number"`
	CreatedAt       int64          `json:"created_at"`
	UpdatedAt       int64          `json:"updated_at"`
}

type OrderItem struct {
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	SKU         string  `json:"sku"`
	Quantity    int32   `json:"quantity"`
	UnitPrice   float32 `json:"unit_price"`
	TotalPrice  float32 `json:"total_price"`
	ImageURL    string  `json:"image_url"`
}

type PaymentRequest struct {
	OrderID       string  `json:"order_id"`
	Amount        float32 `json:"amount"`
	Currency      string  `json:"currency"`
	PaymentMethod string  `json:"payment_method"`
	UserID        string  `json:"user_id"`
}

type PaymentResult struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	Provider      string `json:"provider"`
}

type UserProfile struct {
	ID        string   `json:"id"`
	Email     string   `json:"email"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Phone     string   `json:"phone"`
	AvatarURL string   `json:"avatar_url"`
	Role      string   `json:"role"`
	CreatedAt int64    `json:"created_at"`
	Addresses []*Address `json:"addresses"`
	Wishlist  []*WishlistItem `json:"wishlist"`
}

type Address struct {
	ID         string `json:"id"`
	FullName   string `json:"full_name"`
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
	Phone      string `json:"phone"`
	IsDefault  bool   `json:"is_default"`
}

type WishlistItem struct {
	ID          string  `json:"id"`
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	ImageURL    string  `json:"image_url"`
	Price       float32 `json:"price"`
	Currency    string  `json:"currency"`
	AddedAt     int64   `json:"added_at"`
}

type SellerProfile struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	LogoURL     string  `json:"logo_url"`
	AvgRating   float32 `json:"avg_rating"`
	ProductCount int32  `json:"product_count"`
	TotalReviews int32  `json:"total_reviews"`
	IsVerified  bool    `json:"is_verified"`
	CreatedAt   string  `json:"created_at"`
}

type SearchQuery struct {
	Query    string
	Category string
	Brand    string
	MinPrice float32
	MaxPrice float32
	Sort     string
	Page     int32
	PageSize int32
}

type CatalogQuery struct {
	Query    string
	Category string
	Brand    string
	MinPrice float32
	MaxPrice float32
	Sort     string
	Page     int32
	PageSize int32
}

type Notification struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Title    string `json:"title"`
	Message  string `json:"message"`
	Type     string `json:"type"`
	IsRead   bool   `json:"is_read"`
	CreatedAt int64 `json:"created_at"`
}

// Pagination is a shared pagination response.
type Pagination struct {
	Page      int32 `json:"page"`
	PageSize  int32 `json:"page_size"`
	Total     int32 `json:"total"`
	TotalPages int32 `json:"total_pages"`
}

// NewGRPCClient creates a new gRPC client pool with connections to all services.
func NewGRPCClient(ctx context.Context, endpoints ServiceEndpoints) (*ServiceClient, error) {
	c := &GRPCClient{}

	var err error

	c.catalogConn, err = grpc.DialContext(ctx, endpoints.Catalog.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial catalog: %w", err)
	}

	c.authConn, err = grpc.DialContext(ctx, endpoints.Auth.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial auth: %w", err)
	}

	c.cartConn, err = grpc.DialContext(ctx, endpoints.Cart.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial cart: %w", err)
	}

	c.orderConn, err = grpc.DialContext(ctx, endpoints.Order.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial order: %w", err)
	}

	c.paymentConn, err = grpc.DialContext(ctx, endpoints.Payment.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial payment: %w", err)
	}

	c.userConn, err = grpc.DialContext(ctx, endpoints.User.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial user: %w", err)
	}

	c.sellerConn, err = grpc.DialContext(ctx, endpoints.Seller.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial seller: %w", err)
	}

	c.searchConn, err = grpc.DialContext(ctx, endpoints.Search.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial search: %w", err)
	}

	c.notificationConn, err = grpc.DialContext(ctx, endpoints.Notification.DSN(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial notification: %w", err)
	}

	return &ServiceClient{
		Catalog:      &catalogGRPCClient{conn: c.catalogConn},
		Auth:         &authGRPCClient{conn: c.authConn},
		Cart:         &cartGRPCClient{conn: c.cartConn},
		Order:        &orderGRPCClient{conn: c.orderConn},
		Payment:      &paymentGRPCClient{conn: c.paymentConn},
		User:         &userGRPCClient{conn: c.userConn},
		Seller:       &sellerGRPCClient{conn: c.sellerConn},
		Search:       &searchGRPCClient{conn: c.searchConn},
		Notification: &notificationGRPCClient{conn: c.notificationConn},
	}, nil
}

// Close closes all gRPC connections.
func (c *ServiceClient) Close() {
	if c.catalogConn != nil {
		c.catalogConn.Close()
	}
	if c.authConn != nil {
		c.authConn.Close()
	}
	if c.cartConn != nil {
		c.cartConn.Close()
	}
	if c.orderConn != nil {
		c.orderConn.Close()
	}
	if c.paymentConn != nil {
		c.paymentConn.Close()
	}
	if c.userConn != nil {
		c.userConn.Close()
	}
	if c.sellerConn != nil {
		c.sellerConn.Close()
	}
	if c.searchConn != nil {
		c.searchConn.Close()
	}
	if c.notificationConn != nil {
		c.notificationConn.Close()
	}
}

// ==================== gRPC Client Implementations ====================

type catalogGRPCClient struct {
	conn *grpc.ClientConn
}

func (c *catalogGRPCClient) GetProduct(ctx context.Context, id string) (*Product, error) {
	slog.Info("catalog.GetProduct", "id", id)
	// Placeholder: In production this would call the actual gRPC service.
	return &Product{ID: id, Name: "Placeholder Product", Price: 0, IsActive: true}, nil
}

func (c *catalogGRPCClient) GetProducts(ctx context.Context, req *CatalogQuery) ([]*Product, error) {
	slog.Info("catalog.GetProducts", "query", req.Query, "page", req.Page)
	return []*Product{}, nil
}

type authGRPCClient struct {
	conn *grpc.ClientConn
}

func (a *authGRPCClient) Login(ctx context.Context, email, password string) (*AuthToken, error) {
	slog.Info("auth.Login", "email", email)
	return &AuthToken{
		AccessToken:  "placeholder-jwt-token",
		RefreshToken: "placeholder-refresh-token",
		TokenType:    "bearer",
		ExpiresIn:    3600,
	}, nil
}

func (a *authGRPCClient) Register(ctx context.Context, req *RegisterRequest) (*UserBasic, error) {
	slog.Info("auth.Register", "email", req.Email)
	return &UserBasic{
		ID:        "usr_placeholder",
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      "user",
	}, nil
}

func (a *authGRPCClient) ValidateToken(ctx context.Context, token string) (*UserBasic, error) {
	slog.Info("auth.ValidateToken")
	return &UserBasic{ID: "usr_placeholder", Email: "user@example.com", Role: "user"}, nil
}

type cartGRPCClient struct {
	conn *grpc.ClientConn
}

func (c *cartGRPCClient) GetCart(ctx context.Context, userID string) (*Cart, error) {
	slog.Info("cart.GetCart", "user_id", userID)
	return &Cart{CartID: "cart_placeholder", UserID: userID, Items: []*CartItem{}, Currency: "USD"}, nil
}

func (c *cartGRPCClient) AddItem(ctx context.Context, req *CartAddItemRequest) (*Cart, error) {
	slog.Info("cart.AddItem", "user_id", req.UserID, "product_id", req.ProductID)
	return &Cart{CartID: "cart_placeholder", UserID: req.UserID, Currency: "USD"}, nil
}

type orderGRPCClient struct {
	conn *grpc.ClientConn
}

func (o *orderGRPCClient) CreateOrder(ctx context.Context, req *CheckoutRequest) (*Order, error) {
	slog.Info("order.CreateOrder", "user_id", req.UserID, "cart_id", req.CartID)
	return &Order{
		ID:          "ord_placeholder",
		UserID:      req.UserID,
		Status:      "pending",
		TotalAmount: 0,
		Currency:    "USD",
		CreatedAt:   time.Now().Unix(),
	}, nil
}

func (o *orderGRPCClient) GetOrder(ctx context.Context, orderID string) (*Order, error) {
	slog.Info("order.GetOrder", "order_id", orderID)
	return &Order{ID: orderID, Status: "pending"}, nil
}

func (o *orderGRPCClient) GetUserOrders(ctx context.Context, userID string, page, pageSize int) ([]*Order, int64, error) {
	slog.Info("order.GetUserOrders", "user_id", userID, "page", page)
	return []*Order{}, 0, nil
}

type paymentGRPCClient struct {
	conn *grpc.ClientConn
}

func (p *paymentGRPCClient) CreatePayment(ctx context.Context, req *PaymentRequest) (*PaymentResult, error) {
	slog.Info("payment.CreatePayment", "order_id", req.OrderID, "amount", req.Amount)
	return &PaymentResult{
		TransactionID: "txn_placeholder",
		Status:        "completed",
		Provider:      req.PaymentMethod,
	}, nil
}

type userGRPCClient struct {
	conn *grpc.ClientConn
}

func (u *userGRPCClient) GetProfile(ctx context.Context, userID string) (*UserProfile, error) {
	slog.Info("user.GetProfile", "user_id", userID)
	return &UserProfile{
		ID:        userID,
		Email:     "user@example.com",
		FirstName: "John",
		LastName:  "Doe",
		Role:      "user",
		CreatedAt: time.Now().Unix(),
	}, nil
}

type sellerGRPCClient struct {
	conn *grpc.ClientConn
}

func (s *sellerGRPCClient) GetProfile(ctx context.Context, sellerID string) (*SellerProfile, error) {
	slog.Info("seller.GetProfile", "seller_id", sellerID)
	return &SellerProfile{
		ID:         sellerID,
		Name:       "Placeholder Seller",
		Description: "Seller description",
		AvgRating:  4.5,
		ProductCount: 100,
		IsVerified: true,
	}, nil
}

func (s *sellerGRPCClient) GetProducts(ctx context.Context, sellerID string, page, pageSize int) ([]*Product, error) {
	slog.Info("seller.GetProducts", "seller_id", sellerID)
	return []*Product{}, nil
}

type searchGRPCClient struct {
	conn *grpc.ClientConn
}

func (s *searchGRPCClient) Search(ctx context.Context, query string) ([]*Product, error) {
	slog.Info("search.Search", "query", query)
	return []*Product{}, nil
}

type notificationGRPCClient struct {
	conn *grpc.ClientConn
}

func (n *notificationGRPCClient) GetNotifications(ctx context.Context, userID string, page, pageSize int, unreadOnly bool) ([]*Notification, int32, error) {
	slog.Info("notification.GetNotifications", "user_id", userID)
	return []*Notification{}, 0, nil
}
