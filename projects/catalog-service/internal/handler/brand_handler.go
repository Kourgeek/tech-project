package handler

import (
	"context"

	"catalog-service/internal/model"
	brandservice "catalog-service/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pb "catalog-service/proto/gen/catalog/v1"
)

// BrandHandler handles gRPC requests for brands.
type BrandHandler struct {
	pb.UnimplementedCatalogServiceServer

	service *brandservice.BrandService
}

// NewBrandHandler creates a new BrandHandler.
func NewBrandHandler(service *brandservice.BrandService) *BrandHandler {
	return &BrandHandler{service: service}
}

// CreateBrand handles the CreateBrand gRPC request.
func (h *BrandHandler) CreateBrand(ctx context.Context, req *pb.CreateBrandRequest) (*pb.Brand, error) {
	if req.Data == nil {
		return nil, status.Error(codes.InvalidArgument, "brand data is required")
	}

	if req.Data.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "brand name is required")
	}

	brand := &model.Brand{
		Name:        req.Data.Name,
		Slug:        req.Data.Slug,
		Description: req.Data.Description,
		LogoURL:     req.Data.LogoUrl,
		WebsiteURL:  req.Data.WebsiteUrl,
		IsActive:    req.Data.IsActive,
	}

	result, err := h.service.CreateBrand(ctx, brand)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create brand: %v", err)
	}

	return toBrandResponse(result), nil
}

// GetBrand handles the GetBrand gRPC request.
func (h *BrandHandler) GetBrand(ctx context.Context, req *pb.GetBrandRequest) (*pb.Brand, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "brand ID is required")
	}

	brand, err := h.service.GetBrandByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get brand: %v", err)
	}
	if brand == nil {
		return nil, status.Error(codes.NotFound, "brand not found")
	}

	return toBrandResponse(brand), nil
}

// UpdateBrand handles the UpdateBrand gRPC request.
func (h *BrandHandler) UpdateBrand(ctx context.Context, req *pb.UpdateBrandRequest) (*pb.Brand, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "brand ID is required")
	}
	if req.Data == nil {
		return nil, status.Error(codes.InvalidArgument, "brand data is required")
	}

	brand := &model.Brand{
		Name:        req.Data.Name,
		Slug:        req.Data.Slug,
		Description: req.Data.Description,
		LogoURL:     req.Data.LogoUrl,
		WebsiteURL:  req.Data.WebsiteUrl,
		IsActive:    req.Data.IsActive,
	}

	result, err := h.service.UpdateBrand(ctx, req.Id, brand)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update brand: %v", err)
	}

	return toBrandResponse(result), nil
}

// DeleteBrand handles the DeleteBrand gRPC request.
func (h *BrandHandler) DeleteBrand(ctx context.Context, req *pb.DeleteBrandRequest) (*pb.DeleteBrandResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "brand ID is required")
	}

	if err := h.service.SoftDeleteBrand(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete brand: %v", err)
	}

	return &pb.DeleteBrandResponse{}, nil
}

// ListBrands handles the ListBrands gRPC request.
func (h *BrandHandler) ListBrands(ctx context.Context, req *pb.ListBrandsRequest) (*pb.ListBrandsResponse, error) {
	limit := int(req.Limit)
	offset := int(req.Offset)

	if limit == 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	brands, err := h.service.ListBrands(ctx, limit, offset)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list brands: %v", err)
	}

	count, _ := h.service.GetBrandCount(ctx)

	return &pb.ListBrandsResponse{
		Brands: toBrandsResponse(brands),
		Total:  count,
	}, nil
}

// SearchBrands handles the SearchBrands gRPC request.
func (h *BrandHandler) SearchBrands(ctx context.Context, req *pb.SearchBrandsRequest) (*pb.SearchBrandsResponse, error) {
	if req.Query == "" {
		return nil, status.Error(codes.InvalidArgument, "search query is required")
	}

	limit := int(req.Limit)
	if limit == 0 {
		limit = 20
	}

	brands, err := h.service.SearchBrands(ctx, req.Query, limit)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to search brands: %v", err)
	}

	return &pb.SearchBrandsResponse{
		Brands: toBrandsResponse(brands),
	}, nil
}

// toBrandResponse converts a Brand model to a Brand proto message.
func toBrandResponse(brand *model.Brand) *pb.Brand {
	return &pb.Brand{
		Id:          brand.ID,
		Name:        brand.Name,
		Slug:        brand.Slug,
		Description: brand.Description,
		LogoUrl:     brand.LogoURL,
		WebsiteUrl:  brand.WebsiteURL,
		IsActive:    brand.IsActive,
		CreatedAt:   brand.CreatedAt.Unix(),
		UpdatedAt:   brand.UpdatedAt.Unix(),
		DeletedAt:   brand.DeletedAt.Unix(),
		Count:       brand.Count,
	}
}

// toBrandsResponse converts a slice of Brand models to Brand proto messages.
func toBrandsResponse(brands []model.Brand) []*pb.Brand {
	result := make([]*pb.Brand, len(brands))
	for i, brand := range brands {
		result[i] = toBrandResponse(&brand)
	}
	return result
}
