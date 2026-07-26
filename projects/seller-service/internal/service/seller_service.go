package service

import (
	"context"
	"fmt"

	"seller-service/internal/model"
	"seller-service/internal/repository"
	"seller-service/internal/catalog_client"
	"seller-service/internal/order_client"
)

// SellerService handles seller business logic.
type SellerService struct {
	sellerRepo      *repository.SellerRepository
	accountRepo     *repository.SellerAccountRepository
	documentRepo    *repository.SellerDocumentRepository
	catalogClient   *catalog_client.CatalogClient
	orderClient     *order_client.OrderClient
}

// NewSellerService creates a new SellerService.
func NewSellerService(
	sellerRepo *repository.SellerRepository,
	accountRepo *repository.SellerAccountRepository,
	documentRepo *repository.SellerDocumentRepository,
	catalogClient *catalog_client.CatalogClient,
	orderClient *order_client.OrderClient,
) *SellerService {
	return &SellerService{
		sellerRepo:    sellerRepo,
		accountRepo:   accountRepo,
		documentRepo:  documentRepo,
		catalogClient: catalogClient,
		orderClient:   orderClient,
	}
}

// RegisterSeller creates a new seller account linked to a user.
func (s *SellerService) RegisterSeller(ctx context.Context, userID, businessName, businessDescription, taxID, logoURL string) (*model.Seller, error) {
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	if businessName == "" {
		return nil, fmt.Errorf("business_name is required")
	}

	// Check if user already has a pending seller account
	existing, err := s.sellerRepo.GetPendingSellerByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing seller: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("user already has a pending seller application")
	}

	// Check if user already has an active seller account
	existingActive, err := s.sellerRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller by user_id: %w", err)
	}
	if existingActive != nil && existingActive.Status == model.SellerStatusActive {
		return nil, fmt.Errorf("user already has an active seller account")
	}

	// Create new seller
	seller := model.NewSeller(userID, businessName, businessDescription, taxID, logoURL)

	if err := s.sellerRepo.Create(ctx, seller); err != nil {
		return nil, fmt.Errorf("failed to create seller: %w", err)
	}

	// Notify Catalog Service to create seller profile
	if s.catalogClient != nil {
		_ = s.catalogClient.NotifySellerCreated(ctx, userID, seller.ID)
	}

	return seller, nil
}

// GetSeller retrieves a seller by ID.
func (s *SellerService) GetSeller(ctx context.Context, sellerID string) (*model.Seller, error) {
	if sellerID == "" {
		return nil, fmt.Errorf("seller_id is required")
	}

	seller, err := s.sellerRepo.GetByID(ctx, sellerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller: %w", err)
	}
	if seller == nil {
		return nil, fmt.Errorf("seller not found: %s", sellerID)
	}

	return seller, nil
}

// GetSellerByUserID retrieves a seller by user ID.
func (s *SellerService) GetSellerByUserID(ctx context.Context, userID string) (*model.Seller, error) {
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	seller, err := s.sellerRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller by user_id: %w", err)
	}
	if seller == nil {
		return nil, fmt.Errorf("seller not found for user: %s", userID)
	}

	return seller, nil
}

// UpdateSeller updates a seller's profile.
func (s *SellerService) UpdateSeller(ctx context.Context, sellerID string, businessName, businessDescription, taxID, logoURL string) (*model.Seller, error) {
	if sellerID == "" {
		return nil, fmt.Errorf("seller_id is required")
	}

	seller, err := s.sellerRepo.GetByID(ctx, sellerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller: %w", err)
	}
	if seller == nil {
		return nil, fmt.Errorf("seller not found: %s", sellerID)
	}

	if businessName != "" {
		seller.BusinessName = businessName
	}
	if businessDescription != "" {
		seller.BusinessDescription = businessDescription
	}
	if taxID != "" {
		seller.TaxID = taxID
	}
	if logoURL != "" {
		seller.LogoURL = logoURL
	}

	if err := s.sellerRepo.Update(ctx, seller); err != nil {
		return nil, fmt.Errorf("failed to update seller: %w", err)
	}

	return seller, nil
}

// UpdateSellerStatus updates the status of a seller.
func (s *SellerService) UpdateSellerStatus(ctx context.Context, sellerID, status string) (*model.Seller, error) {
	if sellerID == "" {
		return nil, fmt.Errorf("seller_id is required")
	}
	if status == "" {
		return nil, fmt.Errorf("status is required")
	}

	validStatuses := map[string]bool{
		model.SellerStatusPending:     true,
		model.SellerStatusActive:      true,
		model.SellerStatusSuspended:   true,
		model.SellerStatusRejected:    true,
		model.SellerStatusDeactivated: true,
	}
	if !validStatuses[status] {
		return nil, fmt.Errorf("invalid status: %s", status)
	}

	if err := s.sellerRepo.UpdateStatus(ctx, sellerID, status); err != nil {
		return nil, fmt.Errorf("failed to update seller status: %w", err)
	}

	// Notify Catalog Service
	if s.catalogClient != nil {
		_ = s.catalogClient.NotifySellerStatusChanged(ctx, sellerID, status)
	}

	seller, err := s.sellerRepo.GetByID(ctx, sellerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated seller: %w", err)
	}
	return seller, nil
}

// DeleteSeller deactivates a seller.
func (s *SellerService) DeleteSeller(ctx context.Context, sellerID string) error {
	if sellerID == "" {
		return fmt.Errorf("seller_id is required")
	}

	seller, err := s.sellerRepo.GetByID(ctx, sellerID)
	if err != nil {
		return fmt.Errorf("failed to get seller: %w", err)
	}
	if seller == nil {
		return fmt.Errorf("seller not found: %s", sellerID)
	}

	if err := s.sellerRepo.Delete(ctx, sellerID); err != nil {
		return fmt.Errorf("failed to delete seller: %w", err)
	}

	return nil
}

// ==================== Account Operations ====================

// CreateSellerAccount creates a bank account for a seller.
func (s *SellerService) CreateSellerAccount(ctx context.Context, sellerID, bankName, accountNumber, routingNumber, accountHolderName string) (*model.SellerAccount, error) {
	if sellerID == "" {
		return nil, fmt.Errorf("seller_id is required")
	}

	// Verify seller exists
	seller, err := s.sellerRepo.GetByID(ctx, sellerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller: %w", err)
	}
	if seller == nil {
		return nil, fmt.Errorf("seller not found: %s", sellerID)
	}

	account := model.NewSellerAccount(sellerID, bankName, accountNumber, routingNumber, accountHolderName)

	if err := s.accountRepo.Create(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to create seller account: %w", err)
	}

	return account, nil
}

// GetSellerAccount retrieves a seller's bank account.
func (s *SellerService) GetSellerAccount(ctx context.Context, accountID string) (*model.SellerAccount, error) {
	if accountID == "" {
		return nil, fmt.Errorf("account_id is required")
	}

	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller account: %w", err)
	}
	if account == nil {
		return nil, fmt.Errorf("seller account not found: %s", accountID)
	}

	return account, nil
}

// GetSellerAccountBySellerID retrieves a seller's active bank account.
func (s *SellerService) GetSellerAccountBySellerID(ctx context.Context, sellerID string) (*model.SellerAccount, error) {
	if sellerID == "" {
		return nil, fmt.Errorf("seller_id is required")
	}

	account, err := s.accountRepo.GetBySellerID(ctx, sellerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller account: %w", err)
	}

	return account, nil
}

// UpdateSellerAccount updates a seller's bank account.
func (s *SellerService) UpdateSellerAccount(ctx context.Context, accountID, bankName, accountNumber, routingNumber, accountHolderName string) (*model.SellerAccount, error) {
	if accountID == "" {
		return nil, fmt.Errorf("account_id is required")
	}

	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller account: %w", err)
	}
	if account == nil {
		return nil, fmt.Errorf("seller account not found: %s", accountID)
	}

	if bankName != "" {
		account.BankName = bankName
	}
	if accountNumber != "" {
		account.AccountNumber = accountNumber
	}
	if routingNumber != "" {
		account.RoutingNumber = routingNumber
	}
	if accountHolderName != "" {
		account.AccountHolderName = accountHolderName
	}

	if err := s.accountRepo.Update(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to update seller account: %w", err)
	}

	return account, nil
}

// ==================== Document Operations ====================

// UploadSellerDocument uploads a document for a seller.
func (s *SellerService) UploadSellerDocument(ctx context.Context, sellerID, docType, fileURL string) (*model.SellerDocument, error) {
	if sellerID == "" {
		return nil, fmt.Errorf("seller_id is required")
	}
	if docType == "" {
		return nil, fmt.Errorf("document type is required")
	}

	// Verify seller exists
	seller, err := s.sellerRepo.GetByID(ctx, sellerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller: %w", err)
	}
	if seller == nil {
		return nil, fmt.Errorf("seller not found: %s", sellerID)
	}

	doc := model.NewSellerDocument(sellerID, docType, fileURL)

	if err := s.documentRepo.Create(ctx, doc); err != nil {
		return nil, fmt.Errorf("failed to create seller document: %w", err)
	}

	// Update seller's verification doc URL if it's a primary document
	if docType == "business_license" || docType == "tax_certificate" {
		seller.VerificationDocURL = fileURL
		_ = s.sellerRepo.Update(ctx, seller)
	}

	return doc, nil
}

// GetSellerDocument retrieves a document by ID.
func (s *SellerService) GetSellerDocument(ctx context.Context, documentID string) (*model.SellerDocument, error) {
	if documentID == "" {
		return nil, fmt.Errorf("document_id is required")
	}

	doc, err := s.documentRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller document: %w", err)
	}
	if doc == nil {
		return nil, fmt.Errorf("seller document not found: %s", documentID)
	}

	return doc, nil
}

// ListSellerDocuments retrieves documents for a seller.
func (s *SellerService) ListSellerDocuments(ctx context.Context, sellerID, docType, status string, page, pageSize int) ([]*model.SellerDocument, int64, error) {
	if sellerID == "" {
		return nil, 0, fmt.Errorf("seller_id is required")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	docs, total, err := s.documentRepo.ListBySellerID(ctx, sellerID, docType, status, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list seller documents: %w", err)
	}

	return docs, total, nil
}

// VerifySellerDocument verifies or rejects a document.
func (s *SellerService) VerifySellerDocument(ctx context.Context, documentID, status, notes string) (*model.SellerDocument, error) {
	if documentID == "" {
		return nil, fmt.Errorf("document_id is required")
	}
	if status == "" {
		return nil, fmt.Errorf("status is required")
	}

	validStatuses := map[string]bool{
		model.DocumentStatusApproved: true,
		model.DocumentStatusRejected: true,
	}
	if !validStatuses[status] {
		return nil, fmt.Errorf("invalid verification status: %s", status)
	}

	doc, err := s.documentRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller document: %w", err)
	}
	if doc == nil {
		return nil, fmt.Errorf("seller document not found: %s", documentID)
	}

	if err := s.documentRepo.UpdateStatus(ctx, documentID, status, notes); err != nil {
		return nil, fmt.Errorf("failed to update document status: %w", err)
	}

	// If document is approved, update seller status
	if status == model.DocumentStatusApproved {
		seller, err := s.sellerRepo.GetByID(ctx, doc.SellerID)
		if err == nil && seller != nil && seller.Status == model.SellerStatusPending {
			_ = s.sellerRepo.UpdateStatus(ctx, seller.ID, model.SellerStatusActive)
		}
	}

	updatedDoc, err := s.documentRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated document: %w", err)
	}
	return updatedDoc, nil
}

// ==================== Product Operations ====================

// GetSellerProducts retrieves products for a seller via Catalog Service.
func (s *SellerService) GetSellerProducts(ctx context.Context, sellerID string, page, pageSize int, status, categoryID string) ([]*catalog_client.CatalogProduct, int64, error) {
	if sellerID == "" {
		return nil, 0, fmt.Errorf("seller_id is required")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	if s.catalogClient == nil {
		return nil, 0, fmt.Errorf("catalog client not configured")
	}

	products, total, err := s.catalogClient.GetProductsBySeller(ctx, sellerID, page, pageSize, status, categoryID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get seller products: %w", err)
	}

	return products, total, nil
}

// UpdateProductStatus updates a product's status via Catalog Service.
func (s *SellerService) UpdateProductStatus(ctx context.Context, productID, status string) error {
	if productID == "" {
		return fmt.Errorf("product_id is required")
	}
	if status == "" {
		return fmt.Errorf("status is required")
	}

	if s.catalogClient == nil {
		return fmt.Errorf("catalog client not configured")
	}

	return s.catalogClient.UpdateProductStatus(ctx, productID, status)
}

// ==================== Order Operations ====================

// GetSellerOrders retrieves orders for a seller via Order Service.
func (s *SellerService) GetSellerOrders(ctx context.Context, sellerID, status string, page, pageSize int) ([]*order_client.OrderInfo, int64, error) {
	if sellerID == "" {
		return nil, 0, fmt.Errorf("seller_id is required")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	if s.orderClient == nil {
		return nil, 0, fmt.Errorf("order client not configured")
	}

	orders, total, err := s.orderClient.GetOrdersBySeller(ctx, sellerID, status, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get seller orders: %w", err)
	}

	return orders, total, nil
}

// UpdateOrderStatus updates an order's status via Order Service.
func (s *SellerService) UpdateOrderStatus(ctx context.Context, sellerID, orderID, status, trackingNumber string) error {
	if sellerID == "" {
		return fmt.Errorf("seller_id is required")
	}
	if orderID == "" {
		return fmt.Errorf("order_id is required")
	}
	if status == "" {
		return fmt.Errorf("status is required")
	}

	if s.orderClient == nil {
		return fmt.Errorf("order client not configured")
	}

	return s.orderClient.UpdateOrderStatus(ctx, orderID, status, trackingNumber)
}

// ==================== Statistics Operations ====================

// GetSellerStats retrieves statistics for a seller.
func (s *SellerService) GetSellerStats(ctx context.Context, sellerID, period string) (*model.SellerStats, error) {
	if sellerID == "" {
		return nil, fmt.Errorf("seller_id is required")
	}

	// Get seller info
	seller, err := s.sellerRepo.GetByID(ctx, sellerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seller: %w", err)
	}
	if seller == nil {
		return nil, fmt.Errorf("seller not found: %s", sellerID)
	}

	// Get product count
	productCount, err := s.sellerRepo.CountBySellerID(ctx, sellerID)
	if err != nil {
		productCount = 0
	}

	// Get order stats from Order Service
	var orderStats map[string]int64
	var revenueStats map[string]float64
	if s.orderClient != nil {
		orderStats, revenueStats, err = s.orderClient.GetSellerOrderStats(ctx, sellerID, period)
		if err != nil {
			orderStats = make(map[string]int64)
			revenueStats = make(map[string]float64)
		}
	}

	stats := &model.SellerStats{
		SellerID:      sellerID,
		TotalOrders:   orderStats["total"],
		PendingOrders: orderStats["pending"],
		ProcessingOrders: orderStats["processing"],
		ShippedOrders: orderStats["shipped"],
		DeliveredOrders: orderStats["delivered"],
		CancelledOrders: orderStats["cancelled"],
		TotalRevenue:  revenueStats["total"],
		Rating:        seller.Rating,
		TotalRatings:  seller.TotalRatings,
		TotalProducts: productCount,
		ActiveProducts: productCount,
	}

	if stats.TotalOrders > 0 {
		stats.AverageOrderValue = stats.TotalRevenue / float64(stats.TotalOrders)
	}

	if period == "monthly" {
		stats.MonthlyRevenue = revenueStats["monthly"]
		stats.MonthlyOrders = orderStats["monthly"]
		if stats.TotalRevenue > 0 && revenueStats["monthly"] > 0 {
			stats.RevenueGrowthRate = (revenueStats["monthly"] - stats.TotalRevenue) / stats.TotalRevenue * 100
		}
	}

	return stats, nil
}

// SellerStats holds statistics data.
type SellerStats struct {
	SellerID         string
	TotalOrders      int64
	PendingOrders    int64
	ProcessingOrders int64
	ShippedOrders    int64
	DeliveredOrders  int64
	CancelledOrders  int64
	TotalRevenue     float64
	AverageOrderValue float64
	Rating           float64
	TotalRatings     int32
	TotalProducts    int64
	ActiveProducts   int64
	LowStockProducts int32
	MonthlyRevenue   float64
	MonthlyOrders    int64
	RevenueGrowthRate float64
}
