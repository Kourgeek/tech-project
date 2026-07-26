package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"catalog-service/internal/model"
	"catalog-service/internal/repository"

	"github.com/google/uuid"
)

// ProductService handles business logic for products.
type ProductService struct {
	repo *repository.ProductRepository
}

// NewProductService creates a new ProductService.
func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// CreateProduct creates a new product.
func (s *ProductService) CreateProduct(ctx context.Context, input *model.Product) (*model.Product, error) {
	if input.Name == "" {
		return nil, errors.New("product name is required")
	}

	if input.SKU != "" {
		exists, err := s.repo.ExistsBySKU(ctx, input.SKU, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to check SKU: %w", err)
		}
		if exists {
			return nil, fmt.Errorf("product with SKU '%s' already exists", input.SKU)
		}
	}

	if input.Status == "" {
		input.Status = model.ProductStatusDraft
	}

	if err := s.repo.Create(ctx, input); err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	return input, nil
}

// GetProductByID retrieves a product by ID.
func (s *ProductService) GetProductByID(ctx context.Context, id string) (*model.Product, error) {
	if id == "" {
		return nil, errors.New("product ID is required")
	}

	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("invalid product ID format: %w", err)
	}

	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	if product == nil {
		return nil, fmt.Errorf("product not found")
	}

	return product, nil
}

// GetProductBySKU retrieves a product by SKU.
func (s *ProductService) GetProductBySKU(ctx context.Context, sku string) (*model.Product, error) {
	if sku == "" {
		return nil, errors.New("product SKU is required")
	}

	product, err := s.repo.GetBySKU(ctx, sku)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	if product == nil {
		return nil, fmt.Errorf("product not found")
	}

	return product, nil
}

// UpdateProduct updates an existing product.
func (s *ProductService) UpdateProduct(ctx context.Context, id string, input *model.Product) (*model.Product, error) {
	if id == "" {
		return nil, errors.New("product ID is required")
	}

	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	if product == nil {
		return nil, fmt.Errorf("product not found")
	}

	// Update fields
	if input.Name != "" {
		product.Name = input.Name
	}
	if input.SKU != "" {
		if input.SKU != product.SKU {
			exists, err := s.repo.ExistsBySKU(ctx, input.SKU, &id)
			if err != nil {
				return nil, fmt.Errorf("failed to check SKU: %w", err)
			}
			if exists {
				return nil, fmt.Errorf("product with SKU '%s' already exists", input.SKU)
			}
		}
		product.SKU = input.SKU
	}
	if input.Description != "" {
		product.Description = input.Description
	}
	if input.BasePrice != nil {
		product.BasePrice = input.BasePrice
	}
	if input.Status != "" {
		product.Status = input.Status
	}
	if input.BrandID != "" {
		product.BrandID = input.BrandID
	}
	if input.Attributes != nil {
		product.Attributes = input.Attributes
	}
	if input.Tags != nil {
		product.Tags = input.Tags
	}

	if err := s.repo.Update(ctx, product); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	return product, nil
}

// SoftDeleteProduct performs a soft delete on a product.
func (s *ProductService) SoftDeleteProduct(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("product ID is required")
	}

	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get product: %w", err)
	}
	if product == nil {
		return fmt.Errorf("product not found")
	}

	return s.repo.SoftDelete(ctx, id)
}

// ListProducts retrieves a list of products with pagination and filtering.
func (s *ProductService) ListProducts(ctx context.Context, filters repository.ProductFilters) ([]model.Product, error) {
	products, err := s.repo.List(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}

	return products, nil
}

// GetProductCount returns the count of products with optional filters.
func (s *ProductService) GetProductCount(ctx context.Context, filters repository.ProductFilters) (int64, error) {
	count, err := s.repo.Count(ctx, filters)
	if err != nil {
		return 0, fmt.Errorf("failed to count products: %w", err)
	}

	return count, nil
}

// SearchProducts performs a search across products.
func (s *ProductService) SearchProducts(ctx context.Context, query string, limit int) ([]model.Product, error) {
	products, err := s.repo.SearchProducts(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search products: %w", err)
	}

	return products, nil
}

// GetProductsByCategory retrieves products for a specific category.
func (s *ProductService) GetProductsByCategory(ctx context.Context, categoryID string) ([]model.Product, error) {
	if categoryID == "" {
		return nil, errors.New("category ID is required")
	}

	if _, err := uuid.Parse(categoryID); err != nil {
		return nil, fmt.Errorf("invalid category ID format: %w", err)
	}

	products, err := s.repo.GetProductsByCategory(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to get products by category: %w", err)
	}

	return products, nil
}

// GetProductsByBrand retrieves products for a specific brand.
func (s *ProductService) GetProductsByBrand(ctx context.Context, brandID string) ([]model.Product, error) {
	if brandID == "" {
		return nil, errors.New("brand ID is required")
	}

	if _, err := uuid.Parse(brandID); err != nil {
		return nil, fmt.Errorf("invalid brand ID format: %w", err)
	}

	products, err := s.repo.GetProductsByBrand(ctx, brandID)
	if err != nil {
		return nil, fmt.Errorf("failed to get products by brand: %w", err)
	}

	return products, nil
}

// GetPublishedCount returns the count of published products.
func (s *ProductService) GetPublishedCount(ctx context.Context) (int64, error) {
	count, err := s.repo.GetPublishedCount(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get published count: %w", err)
	}

	return count, nil
}

// GetTopProducts retrieves top products.
func (s *ProductService) GetTopProducts(ctx context.Context, limit int) ([]model.Product, error) {
	products, err := s.repo.GetTopProducts(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top products: %w", err)
	}

	return products, nil
}

// UpdateProductStatus updates the status of a product.
func (s *ProductService) UpdateProductStatus(ctx context.Context, id, status string) error {
	if id == "" {
		return errors.New("product ID is required")
	}

	if status == "" {
		return errors.New("status is required")
	}

	// Validate status
	if !isValidProductStatus(status) {
		return fmt.Errorf("invalid status: %s", status)
	}

	return s.repo.UpdateProductStatus(ctx, id, status)
}

// isValidProductStatus checks if the status is valid.
func isValidProductStatus(status string) bool {
	return status == string(model.ProductStatusDraft) ||
		status == string(model.ProductStatusPublished) ||
		status == string(model.ProductStatusArchived)
}

// generateSlug generates a slug from a string.
func generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")

	// Remove special characters
	var result strings.Builder
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			result.WriteRune(r)
		}
	}
	slug = result.String()

	// Remove consecutive hyphens
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}

	// Trim hyphens
	slug = strings.Trim(slug, "-")

	return slug
}
