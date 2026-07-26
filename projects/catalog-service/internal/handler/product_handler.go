package handler

import (
	"context"

	"catalog-service/internal/model"
	productservice "catalog-service/internal/service"
	"catalog-service/internal/repository"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pb "catalog-service/proto/gen/catalog/v1"
)

// ProductHandler handles gRPC requests for products.
type ProductHandler struct {
	pb.UnimplementedCatalogServiceServer

	service *productservice.ProductService
}

// NewProductHandler creates a new ProductHandler.
func NewProductHandler(service *productservice.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

// CreateProduct handles the CreateProduct gRPC request.
func (h *ProductHandler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.Product, error) {
	if req.Data == nil {
		return nil, status.Error(codes.InvalidArgument, "product data is required")
	}

	if req.Data.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "product name is required")
	}

	var basePrice *float64
	if req.Data.BasePrice != nil {
		price := float64(req.Data.BasePrice.Value)
		basePrice = &price
	}

	// Convert tags
	var tags []string
	if req.Data.Tags != nil {
		tags = req.Data.Tags.Value
	}

	product := &model.Product{
		Name:        req.Data.Name,
		SKU:         req.Data.Sku,
		Description: req.Data.Description,
		BasePrice:   basePrice,
		Status:      model.ProductStatus(req.Data.Status),
		BrandID:     req.Data.BrandId,
		Tags:        tags,
	}

	result, err := h.service.CreateProduct(ctx, product)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create product: %v", err)
	}

	return toProductResponse(result), nil
}

// GetProduct handles the GetProduct gRPC request.
func (h *ProductHandler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "product ID is required")
	}

	product, err := h.service.GetProductByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get product: %v", err)
	}
	if product == nil {
		return nil, status.Error(codes.NotFound, "product not found")
	}

	return toProductResponse(product), nil
}

// UpdateProduct handles the UpdateProduct gRPC request.
func (h *ProductHandler) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.Product, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "product ID is required")
	}
	if req.Data == nil {
		return nil, status.Error(codes.InvalidArgument, "product data is required")
	}

	var basePrice *float64
	if req.Data.BasePrice != nil {
		price := float64(req.Data.BasePrice.Value)
		basePrice = &price
	}

	var tags []string
	if req.Data.Tags != nil {
		tags = req.Data.Tags.Value
	}

	product := &model.Product{
		Name:        req.Data.Name,
		SKU:         req.Data.Sku,
		Description: req.Data.Description,
		BasePrice:   basePrice,
		Status:      model.ProductStatus(req.Data.Status),
		BrandID:     req.Data.BrandId,
		Tags:        tags,
	}

	result, err := h.service.UpdateProduct(ctx, req.Id, product)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update product: %v", err)
	}

	return toProductResponse(result), nil
}

// DeleteProduct handles the DeleteProduct gRPC request.
func (h *ProductHandler) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "product ID is required")
	}

	if err := h.service.SoftDeleteProduct(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete product: %v", err)
	}

	return &pb.DeleteProductResponse{}, nil
}

// ListProducts handles the ListProducts gRPC request.
func (h *ProductHandler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	var categoryID *string
	if req.CategoryId != nil && req.CategoryId.Value != "" {
		categoryID = &req.CategoryId.Value
	}

	var brandID *string
	if req.BrandId != nil && req.BrandId.Value != "" {
		brandID = &req.BrandId.Value
	}

	var status *string
	if req.Status != "" {
		s := string(req.Status)
		status = &s
	}

	filters := repository.ProductFilters{
		CategoryID: categoryID,
		BrandID:    brandID,
		Status:     status,
		MinPrice:   toFloat64(req.MinPrice),
		MaxPrice:   toFloat64(req.MaxPrice),
		Limit:      int(req.Limit),
		Offset:     int(req.Offset),
	}

	if filters.Limit == 0 {
		filters.Limit = 20
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}

	products, err := h.service.ListProducts(ctx, filters)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list products: %v", err)
	}

	count, _ := h.service.GetProductCount(ctx, filters)

	return &pb.ListProductsResponse{
		Products: toProductsResponse(products),
		Total:    count,
	}, nil
}

// SearchProducts handles the SearchProducts gRPC request.
func (h *ProductHandler) SearchProducts(ctx context.Context, req *pb.SearchProductsRequest) (*pb.SearchProductsResponse, error) {
	if req.Query == "" {
		return nil, status.Error(codes.InvalidArgument, "search query is required")
	}

	limit := int(req.Limit)
	if limit == 0 {
		limit = 20
	}

	products, err := h.service.SearchProducts(ctx, req.Query, limit)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to search products: %v", err)
	}

	return &pb.SearchProductsResponse{
		Products: toProductsResponse(products),
	}, nil
}

// GetProductsByCategory handles the GetProductsByCategory gRPC request.
func (h *ProductHandler) GetProductsByCategory(ctx context.Context, req *pb.GetProductsByCategoryRequest) (*pb.GetProductsByCategoryResponse, error) {
	if req.CategoryId == "" {
		return nil, status.Error(codes.InvalidArgument, "category ID is required")
	}

	products, err := h.service.GetProductsByCategory(ctx, req.CategoryId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get products by category: %v", err)
	}

	return &pb.GetProductsByCategoryResponse{
		Products: toProductsResponse(products),
	}, nil
}

// GetProductsByBrand handles the GetProductsByBrand gRPC request.
func (h *ProductHandler) GetProductsByBrand(ctx context.Context, req *pb.GetProductsByBrandRequest) (*pb.GetProductsByBrandResponse, error) {
	if req.BrandId == "" {
		return nil, status.Error(codes.InvalidArgument, "brand ID is required")
	}

	products, err := h.service.GetProductsByBrand(ctx, req.BrandId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get products by brand: %v", err)
	}

	return &pb.GetProductsByBrandResponse{
		Products: toProductsResponse(products),
	}, nil
}

// toProductResponse converts a Product model to a Product proto message.
func toProductResponse(product *model.Product) *pb.Product {
	var basePrice *pb.FloatValue
	if product.BasePrice != nil {
		basePrice = &pb.FloatValue{Value: float32(*product.BasePrice)}
	}

	return &pb.Product{
		Id:          product.ID,
		Name:        product.Name,
		Sku:         product.SKU,
		Description: product.Description,
		BasePrice:   basePrice,
		Status:      string(product.Status),
		BrandId:     product.BrandID,
		Tags:        product.Tags,
		CreatedAt:   product.CreatedAt.Unix(),
		UpdatedAt:   product.UpdatedAt.Unix(),
		DeletedAt:   product.DeletedAt.Unix(),
	}
}

// toProductsResponse converts a slice of Product models to Product proto messages.
func toProductsResponse(products []model.Product) []*pb.Product {
	result := make([]*pb.Product, len(products))
	for i, product := range products {
		result[i] = toProductResponse(&product)
	}
	return result
}

// toFloat64 converts a *pb.FloatValue to *float64.
func toFloat64(f *pb.FloatValue) *float64 {
	if f == nil {
		return nil
	}
	v := float64(f.Value)
	return &v
}
