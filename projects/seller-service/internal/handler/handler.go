package handler

import (
	"context"
	"fmt"
	"time"

	pb "seller-service/proto/gen/seller/v1"
	"seller-service/internal/service"
	"seller-service/internal/catalog_client"
	"seller-service/internal/order_client"
)

// SellerHandler implements the pb.SellerServiceServer gRPC interface.
type SellerHandler struct {
	pb.UnimplementedSellerServiceServer
	sellerService *service.SellerService
}

// NewSellerHandler creates a new SellerHandler.
func NewSellerHandler(sellerService *service.SellerService) *SellerHandler {
	return &SellerHandler{sellerService: sellerService}
}

// ==================== Seller RPCs ====================

func (h *SellerHandler) RegisterSeller(ctx context.Context, req *pb.RegisterSellerRequest) (*pb.Seller, error) {
	if req.GetUserId() == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	if req.GetBusinessName() == "" {
		return nil, fmt.Errorf("business_name is required")
	}

	seller, err := h.sellerService.RegisterSeller(
		ctx,
		req.GetUserId(),
		req.GetBusinessName(),
		req.GetBusinessDescription(),
		req.GetTaxId(),
		req.GetLogoUrl(),
	)
	if err != nil {
		return nil, err
	}

	return toPbSeller(seller), nil
}

func (h *SellerHandler) GetSeller(ctx context.Context, req *pb.GetSellerRequest) (*pb.Seller, error) {
	seller, err := h.sellerService.GetSeller(ctx, req.GetSellerId())
	if err != nil {
		return nil, err
	}
	return toPbSeller(seller), nil
}

func (h *SellerHandler) GetSellerByUserId(ctx context.Context, req *pb.GetSellerByUserIdRequest) (*pb.Seller, error) {
	seller, err := h.sellerService.GetSellerByUserID(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	return toPbSeller(seller), nil
}

func (h *SellerHandler) UpdateSeller(ctx context.Context, req *pb.UpdateSellerRequest) (*pb.Seller, error) {
	seller, err := h.sellerService.UpdateSeller(
		ctx,
		req.GetSellerId(),
		req.GetBusinessName(),
		req.GetBusinessDescription(),
		req.GetTaxId(),
		req.GetLogoUrl(),
	)
	if err != nil {
		return nil, err
	}
	return toPbSeller(seller), nil
}

func (h *SellerHandler) UpdateSellerStatus(ctx context.Context, req *pb.UpdateSellerStatusRequest) (*pb.Seller, error) {
	seller, err := h.sellerService.UpdateSellerStatus(ctx, req.GetSellerId(), req.GetStatus())
	if err != nil {
		return nil, err
	}
	return toPbSeller(seller), nil
}

func (h *SellerHandler) DeleteSeller(ctx context.Context, req *pb.DeleteSellerRequest) (*pb.Empty, error) {
	if err := h.sellerService.DeleteSeller(ctx, req.GetSellerId()); err != nil {
		return nil, err
	}
	return &pb.Empty{}, nil
}

// ==================== Account RPCs ====================

func (h *SellerHandler) CreateSellerAccount(ctx context.Context, req *pb.CreateSellerAccountRequest) (*pb.SellerAccount, error) {
	account, err := h.sellerService.CreateSellerAccount(
		ctx,
		req.GetSellerId(),
		req.GetBankName(),
		req.GetAccountNumber(),
		req.GetRoutingNumber(),
		req.GetAccountHolderName(),
	)
	if err != nil {
		return nil, err
	}
	return toPbSellerAccount(account), nil
}

func (h *SellerHandler) GetSellerAccount(ctx context.Context, req *pb.GetSellerAccountRequest) (*pb.SellerAccount, error) {
	account, err := h.sellerService.GetSellerAccount(ctx, req.GetAccountId())
	if err != nil {
		return nil, err
	}
	return toPbSellerAccount(account), nil
}

func (h *SellerHandler) UpdateSellerAccount(ctx context.Context, req *pb.UpdateSellerAccountRequest) (*pb.SellerAccount, error) {
	account, err := h.sellerService.UpdateSellerAccount(
		ctx,
		req.GetAccountId(),
		req.GetBankName(),
		req.GetAccountNumber(),
		req.GetRoutingNumber(),
		req.GetAccountHolderName(),
	)
	if err != nil {
		return nil, err
	}
	return toPbSellerAccount(account), nil
}

// ==================== Document RPCs ====================

func (h *SellerHandler) UploadSellerDocument(ctx context.Context, req *pb.UploadSellerDocumentRequest) (*pb.SellerDocument, error) {
	doc, err := h.sellerService.UploadSellerDocument(
		ctx,
		req.GetSellerId(),
		req.GetType(),
		req.GetFileUrl(),
	)
	if err != nil {
		return nil, err
	}
	return toPbSellerDocument(doc), nil
}

func (h *SellerHandler) GetSellerDocument(ctx context.Context, req *pb.GetSellerDocumentRequest) (*pb.SellerDocument, error) {
	doc, err := h.sellerService.GetSellerDocument(ctx, req.GetDocumentId())
	if err != nil {
		return nil, err
	}
	return toPbSellerDocument(doc), nil
}

func (h *SellerHandler) ListSellerDocuments(ctx context.Context, req *pb.ListSellerDocumentsRequest) (*pb.ListSellerDocumentsResponse, error) {
	docs, total, err := h.sellerService.ListSellerDocuments(
		ctx,
		req.GetSellerId(),
		req.GetType(),
		req.GetStatus(),
		int(req.GetPage()),
		int(req.GetPageSize()),
	)
	if err != nil {
		return nil, err
	}

	pbDocs := make([]*pb.SellerDocument, 0, len(docs))
	for _, doc := range docs {
		pbDocs = append(pbDocs, toPbSellerDocument(doc))
	}

	pagination := &pb.Pagination{
		Page:       int32(req.GetPage()),
		PageSize:   int32(req.GetPageSize()),
		Total:      int32(total),
		TotalPages: int32((total + int64(req.GetPageSize()) - 1) / int64(req.GetPageSize())),
	}

	return &pb.ListSellerDocumentsResponse{
		Documents:  pbDocs,
		Pagination: pagination,
	}, nil
}

func (h *SellerHandler) VerifySellerDocument(ctx context.Context, req *pb.VerifySellerDocumentRequest) (*pb.SellerDocument, error) {
	doc, err := h.sellerService.VerifySellerDocument(
		ctx,
		req.GetDocumentId(),
		req.GetStatus(),
		req.GetVerificationNotes(),
	)
	if err != nil {
		return nil, err
	}
	return toPbSellerDocument(doc), nil
}

// ==================== Product RPCs ====================

func (h *SellerHandler) GetSellerProducts(ctx context.Context, req *pb.GetSellerProductsRequest) (*pb.GetSellerProductsResponse, error) {
	products, total, err := h.sellerService.GetSellerProducts(
		ctx,
		req.GetSellerId(),
		int(req.GetPage()),
		int(req.GetPageSize()),
		req.GetStatus(),
		req.GetCategoryId(),
	)
	if err != nil {
		return nil, err
	}

	pbProducts := make([]*pb.Product, 0, len(products))
	for _, p := range products {
		pbProducts = append(pbProducts, toPbProduct(p))
	}

	pagination := &pb.Pagination{
		Page:       int32(req.GetPage()),
		PageSize:   int32(req.GetPageSize()),
		Total:      int32(total),
		TotalPages: int32((total + int64(req.GetPageSize()) - 1) / int64(req.GetPageSize())),
	}

	return &pb.GetSellerProductsResponse{
		Products:   pbProducts,
		Pagination: pagination,
	}, nil
}

func (h *SellerHandler) UpdateProductStatus(ctx context.Context, req *pb.UpdateProductStatusRequest) (*pb.Product, error) {
	// Get current product to return it
	// In production, you'd fetch the product first
	if err := h.sellerService.UpdateProductStatus(ctx, req.GetProductId(), req.GetStatus()); err != nil {
		return nil, err
	}

	// Return a minimal product response
	return &pb.Product{
		Id:     req.GetProductId(),
		Status: req.GetStatus(),
	}, nil
}

// ==================== Order RPCs ====================

func (h *SellerHandler) GetSellerOrders(ctx context.Context, req *pb.GetSellerOrdersRequest) (*pb.GetSellerOrdersResponse, error) {
	orders, total, err := h.sellerService.GetSellerOrders(
		ctx,
		req.GetSellerId(),
		req.GetStatus(),
		int(req.GetPage()),
		int(req.GetPageSize()),
	)
	if err != nil {
		return nil, err
	}

	pbOrders := make([]*pb.Order, 0, len(orders))
	for _, o := range orders {
		pbOrders = append(pbOrders, toPbOrder(o))
	}

	pagination := &pb.Pagination{
		Page:       int32(req.GetPage()),
		PageSize:   int32(req.GetPageSize()),
		Total:      int32(total),
		TotalPages: int32((total + int64(req.GetPageSize()) - 1) / int64(req.GetPageSize())),
	}

	return &pb.GetSellerOrdersResponse{
		Orders:     pbOrders,
		Pagination: pagination,
	}, nil
}

func (h *SellerHandler) UpdateOrderStatus(ctx context.Context, req *pb.UpdateOrderStatusRequest) (*pb.Order, error) {
	if err := h.sellerService.UpdateOrderStatus(
		ctx,
		req.GetSellerId(),
		req.GetOrderId(),
		req.GetStatus(),
		req.GetTrackingNumber(),
	); err != nil {
		return nil, err
	}

	return &pb.Order{
		Id:             req.GetOrderId(),
		Status:         req.GetStatus(),
		TrackingNumber: req.GetTrackingNumber(),
	}, nil
}

// ==================== Statistics RPCs ====================

func (h *SellerHandler) GetSellerStats(ctx context.Context, req *pb.GetSellerStatsRequest) (*pb.SellerStats, error) {
	stats, err := h.sellerService.GetSellerStats(ctx, req.GetSellerId(), req.GetPeriod())
	if err != nil {
		return nil, err
	}

	return &pb.SellerStats{
		SellerId:          stats.SellerID,
		TotalOrders:       stats.TotalOrders,
		PendingOrders:     stats.PendingOrders,
		ProcessingOrders:  stats.ProcessingOrders,
		ShippedOrders:     stats.ShippedOrders,
		DeliveredOrders:   stats.DeliveredOrders,
		CancelledOrders:   stats.CancelledOrders,
		TotalRevenue:      stats.TotalRevenue,
		AverageOrderValue: stats.AverageOrderValue,
		Rating:            stats.Rating,
		TotalRatings:      stats.TotalRatings,
		TotalProducts:     stats.TotalProducts,
		ActiveProducts:    stats.ActiveProducts,
		LowStockProducts:  int32(stats.LowStockProducts),
		MonthlyRevenue:    stats.MonthlyRevenue,
		MonthlyOrders:     stats.MonthlyOrders,
		RevenueGrowthRate: stats.RevenueGrowthRate,
	}, nil
}

// ==================== Conversion Helpers ====================

func toPbSeller(s *service.Seller) *pb.Seller {
	if s == nil {
		return nil
	}
	return &pb.Seller{
		Id:                 s.ID,
		UserId:             s.UserID,
		BusinessName:       s.BusinessName,
		BusinessDescription: s.BusinessDescription,
		TaxId:              s.TaxID,
		LogoUrl:            s.LogoURL,
		Status:             s.Status,
		Rating:             s.Rating,
		TotalRatings:       s.TotalRatings,
		TotalSales:         s.TotalSales,
		TotalProducts:      s.TotalProducts,
		VerificationDocUrl: s.VerificationDocURL,
		CreatedAt:          timeToPb(s.CreatedAt),
		UpdatedAt:          timeToPb(s.UpdatedAt),
	}
}

func toPbSellerAccount(a *service.SellerAccount) *pb.SellerAccount {
	if a == nil {
		return nil
	}
	return &pb.SellerAccount{
		Id:                 a.ID,
		SellerId:           a.SellerID,
		BankName:           a.BankName,
		AccountNumber:      a.AccountNumber,
		RoutingNumber:      a.RoutingNumber,
		AccountHolderName:  a.AccountHolderName,
		Status:             a.Status,
		CreatedAt:          timeToPb(a.CreatedAt),
		UpdatedAt:          timeToPb(a.UpdatedAt),
	}
}

func toPbSellerDocument(d *service.SellerDocument) *pb.SellerDocument {
	if d == nil {
		return nil
	}
	return &pb.SellerDocument{
		Id:                 d.ID,
		SellerId:           d.SellerID,
		Type:               d.Type,
		FileUrl:            d.FileURL,
		Status:             d.Status,
		VerificationNotes:  d.VerificationNotes,
		CreatedAt:          timeToPb(d.CreatedAt),
		UpdatedAt:          timeToPb(d.UpdatedAt),
	}
}

func toPbProduct(p *catalog_client.CatalogProduct) *pb.Product {
	if p == nil {
		return nil
	}
	return &pb.Product{
		Id:             p.ID,
		Name:           p.Name,
		Slug:           p.Slug,
		Description:    p.Description,
		Sku:            p.SKU,
		Barcode:        p.Barcode,
		CategoryId:     p.CategoryID,
		BrandId:        p.BrandID,
		SellerId:       p.SellerID,
		Status:         p.Status,
		Price:          p.Price,
		CompareAtPrice: p.CompareAtPrice,
		CostPrice:      p.CostPrice,
		Quantity:       p.Quantity,
		IsActive:       p.IsActive,
		IsFeatured:     p.IsFeatured,
		ImageUrls:      p.ImageURLs,
		CreatedAt:      timeToPbStr(p.CreatedAt),
		UpdatedAt:      timeToPbStr(p.UpdatedAt),
	}
}

func toPbOrder(o *order_client.OrderInfo) *pb.Order {
	if o == nil {
		return nil
	}
	items := make([]*pb.OrderItem, 0, len(o.Items))
	for _, item := range o.Items {
		items = append(items, &pb.OrderItem{
			Id:         item.ID,
			ProductId:  item.ProductID,
			ProductName: item.ProductName,
			Sku:        item.SKU,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice,
			TotalPrice: item.TotalPrice,
			ImageUrl:   item.ImageURL,
		})
	}
	var addr *pb.ShippingAddress
	if o.ShippingAddr != nil {
		addr = &pb.ShippingAddress{
			FullName:   o.ShippingAddr.FullName,
			Line1:      o.ShippingAddr.Line1,
			Line2:      o.ShippingAddr.Line2,
			City:       o.ShippingAddr.City,
			State:      o.ShippingAddr.State,
			PostalCode: o.ShippingAddr.PostalCode,
			Country:    o.ShippingAddr.Country,
			Phone:      o.ShippingAddr.Phone,
		}
	}
	return &pb.Order{
		Id:             o.ID,
		UserId:         o.UserID,
		SellerId:       o.SellerID,
		Status:         o.Status,
		TotalAmount:    o.TotalAmount,
		Currency:       o.Currency,
		Items:          items,
		ShippingAddress: addr,
		TrackingNumber: o.TrackingNumber,
		CreatedAt:      o.CreatedAt,
		UpdatedAt:      o.UpdatedAt,
		CompletedAt:    o.CompletedAt,
	}
}

func timeToPb(t time.Time) *pb.Timestamp {
	return &pb.Timestamp{
		Seconds: t.Unix(),
		Nanos:   int32(t.Nanosecond()),
	}
}

func timeToPbStr(s string) *pb.Timestamp {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil
	}
	return timeToPb(t)
}
