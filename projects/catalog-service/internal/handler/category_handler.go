package handler

import (
	"context"

	"catalog-service/internal/model"
	catalogservice "catalog-service/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pb "catalog-service/proto/gen/catalog/v1"
)

// CategoryHandler handles gRPC requests for categories.
type CategoryHandler struct {
	pb.UnimplementedCatalogServiceServer

	service *catalogservice.CategoryService
}

// NewCategoryHandler creates a new CategoryHandler.
func NewCategoryHandler(service *catalogservice.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

// CreateCategory handles the CreateCategory gRPC request.
func (h *CategoryHandler) CreateCategory(ctx context.Context, req *pb.CreateCategoryRequest) (*pb.Category, error) {
	if req.Data == nil {
		return nil, status.Error(codes.InvalidArgument, "category data is required")
	}

	if req.Data.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "category name is required")
	}

	parentID := ""
	if req.Data.ParentId != nil {
		parentID = req.Data.ParentId.Value
	}

	var parentIDPtr *string
	if parentID != "" {
		parentIDPtr = &parentID
	}

	category := &model.Category{
		Name:     req.Data.Name,
		Slug:     req.Data.Slug,
		ParentID: parentIDPtr,
		IsActive: req.Data.IsActive,
	}

	result, err := h.service.CreateCategory(ctx, category)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create category: %v", err)
	}

	return toCategoryResponse(result), nil
}

// GetCategory handles the GetCategory gRPC request.
func (h *CategoryHandler) GetCategory(ctx context.Context, req *pb.GetCategoryRequest) (*pb.Category, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "category ID is required")
	}

	category, err := h.service.GetCategoryByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get category: %v", err)
	}
	if category == nil {
		return nil, status.Error(codes.NotFound, "category not found")
	}

	return toCategoryResponse(category), nil
}

// UpdateCategory handles the UpdateCategory gRPC request.
func (h *CategoryHandler) UpdateCategory(ctx context.Context, req *pb.UpdateCategoryRequest) (*pb.Category, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "category ID is required")
	}
	if req.Data == nil {
		return nil, status.Error(codes.InvalidArgument, "category data is required")
	}

	parentID := ""
	if req.Data.ParentId != nil {
		parentID = req.Data.ParentId.Value
	}

	var parentIDPtr *string
	if parentID != "" {
		parentIDPtr = &parentID
	}

	category := &model.Category{
		Name:     req.Data.Name,
		Slug:     req.Data.Slug,
		ParentID: parentIDPtr,
		IsActive: req.Data.IsActive,
	}

	result, err := h.service.UpdateCategory(ctx, req.Id, category)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update category: %v", err)
	}

	return toCategoryResponse(result), nil
}

// DeleteCategory handles the DeleteCategory gRPC request.
func (h *CategoryHandler) DeleteCategory(ctx context.Context, req *pb.DeleteCategoryRequest) (*pb.DeleteCategoryResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "category ID is required")
	}

	if err := h.service.SoftDeleteCategory(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete category: %v", err)
	}

	return &pb.DeleteCategoryResponse{}, nil
}

// ListCategories handles the ListCategories gRPC request.
func (h *CategoryHandler) ListCategories(ctx context.Context, req *pb.ListCategoriesRequest) (*pb.ListCategoriesResponse, error) {
	var parentID *string
	if req.ParentId != nil && req.ParentId.Value != "" {
		parentID = &req.ParentId.Value
	}

	limit := int(req.Limit)
	offset := int(req.Offset)

	if limit == 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	categories, err := h.service.ListCategories(ctx, parentID, limit, offset)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list categories: %v", err)
	}

	// Get total count
	count, _ := h.service.GetCategoryCount(ctx, parentID)

	return &pb.ListCategoriesResponse{
		Categories: toCategoriesResponse(categories),
		Total:      count,
	}, nil
}

// GetCategoryTree handles the GetCategoryTree gRPC request.
func (h *CategoryHandler) GetCategoryTree(ctx context.Context, req *pb.GetCategoryTreeRequest) (*pb.GetCategoryTreeResponse, error) {
	tree, err := h.service.GetCategoryTree(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get category tree: %v", err)
	}

	return &pb.GetCategoryTreeResponse{
		Tree: toCategoryTreeResponse(tree),
	}, nil
}

// GetChildCategories handles the GetChildCategories gRPC request.
func (h *CategoryHandler) GetChildCategories(ctx context.Context, req *pb.GetChildCategoriesRequest) (*pb.GetChildCategoriesResponse, error) {
	var parentID *string
	if req.ParentId != nil && req.ParentId.Value != "" {
		parentID = &req.ParentId.Value
	}

	children, err := h.service.GetChildCategories(ctx, "")
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get child categories: %v", err)
	}

	return &pb.GetChildCategoriesResponse{
		Categories: toCategoriesResponse(children),
	}, nil
}

// toCategoryResponse converts a Category model to a Category proto message.
func toCategoryResponse(cat *model.Category) *pb.Category {
	var parentID *pb.StringValue
	if cat.ParentID != nil {
		parentID = &pb.StringValue{Value: *cat.ParentID}
	}

	return &pb.Category{
		Id:         cat.ID,
		Name:       cat.Name,
		Slug:       cat.Slug,
		ParentId:   parentID,
		Level:      int32(cat.Level),
		Path:       cat.Path,
		IsActive:   cat.IsActive,
		CreatedAt:  cat.CreatedAt.Unix(),
		UpdatedAt:  cat.UpdatedAt.Unix(),
		DeletedAt:  cat.DeletedAt.Unix(),
		Count:      cat.Count,
	}
}

// toCategoriesResponse converts a slice of Category models to Category proto messages.
func toCategoriesResponse(categories []model.Category) []*pb.Category {
	result := make([]*pb.Category, len(categories))
	for i, cat := range categories {
		result[i] = toCategoryResponse(&cat)
	}
	return result
}

// toCategoryTreeResponse converts a CategoryTree model to a CategoryTree proto message.
func toCategoryTreeResponse(tree []model.CategoryTree) []*pb.CategoryTree {
	result := make([]*pb.CategoryTree, len(tree))
	for i, t := range tree {
		result[i] = &pb.CategoryTree{
			Category: toCategoryResponse(&t.Category),
			Children: toCategoryTreeResponse(t.Children),
		}
	}
	return result
}
