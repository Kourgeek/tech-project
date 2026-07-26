package service

import (
	"context"
	"errors"
	"fmt"

	"catalog-service/internal/model"
	"catalog-service/internal/repository"

	"github.com/google/uuid"
)

// BrandService handles business logic for brands.
type BrandService struct {
	repo *repository.BrandRepository
}

// NewBrandService creates a new BrandService.
func NewBrandService(repo *repository.BrandRepository) *BrandService {
	return &BrandService{repo: repo}
}

// CreateBrand creates a new brand.
func (s *BrandService) CreateBrand(ctx context.Context, input *model.Brand) (*model.Brand, error) {
	if input.Name == "" {
		return nil, errors.New("brand name is required")
	}

	// Check if slug already exists
	exists, err := s.repo.ExistsBySlug(ctx, input.Slug, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to check slug: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("brand with slug '%s' already exists", input.Slug)
	}

	// Check if name already exists
	exists, err = s.repo.ExistsByName(ctx, input.Name, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to check name: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("brand with name '%s' already exists", input.Name)
	}

	// Set slug if not provided
	if input.Slug == "" {
		input.Slug = generateSlug(input.Name)
	}

	if err := s.repo.Create(ctx, input); err != nil {
		return nil, fmt.Errorf("failed to create brand: %w", err)
	}

	return input, nil
}

// GetBrandByID retrieves a brand by ID.
func (s *BrandService) GetBrandByID(ctx context.Context, id string) (*model.Brand, error) {
	if id == "" {
		return nil, errors.New("brand ID is required")
	}

	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("invalid brand ID format: %w", err)
	}

	brand, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get brand: %w", err)
	}
	if brand == nil {
		return nil, fmt.Errorf("brand not found")
	}

	return brand, nil
}

// GetBrandBySlug retrieves a brand by slug.
func (s *BrandService) GetBrandBySlug(ctx context.Context, slug string) (*model.Brand, error) {
	if slug == "" {
		return nil, errors.New("brand slug is required")
	}

	brand, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("failed to get brand: %w", err)
	}
	if brand == nil {
		return nil, fmt.Errorf("brand not found")
	}

	return brand, nil
}

// UpdateBrand updates an existing brand.
func (s *BrandService) UpdateBrand(ctx context.Context, id string, input *model.Brand) (*model.Brand, error) {
	if id == "" {
		return nil, errors.New("brand ID is required")
	}

	brand, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get brand: %w", err)
	}
	if brand == nil {
		return nil, fmt.Errorf("brand not found")
	}

	// Update fields
	if input.Name != "" {
		if input.Name != brand.Name {
			exists, err := s.repo.ExistsByName(ctx, input.Name, &id)
			if err != nil {
				return nil, fmt.Errorf("failed to check name: %w", err)
			}
			if exists {
				return nil, fmt.Errorf("brand with name '%s' already exists", input.Name)
			}
		}
		brand.Name = input.Name
	}
	if input.Slug != "" {
		if input.Slug != brand.Slug {
			exists, err := s.repo.ExistsBySlug(ctx, input.Slug, &id)
			if err != nil {
				return nil, fmt.Errorf("failed to check slug: %w", err)
			}
			if exists {
				return nil, fmt.Errorf("brand with slug '%s' already exists", input.Slug)
			}
		}
		brand.Slug = input.Slug
	}
	if input.Description != "" {
		brand.Description = input.Description
	}
	if input.LogoURL != "" {
		brand.LogoURL = input.LogoURL
	}
	if input.WebsiteURL != "" {
		brand.WebsiteURL = input.WebsiteURL
	}
	if input.IsActive != brand.IsActive {
		brand.IsActive = input.IsActive
	}

	if err := s.repo.Update(ctx, brand); err != nil {
		return nil, fmt.Errorf("failed to update brand: %w", err)
	}

	return brand, nil
}

// SoftDeleteBrand performs a soft delete on a brand.
func (s *BrandService) SoftDeleteBrand(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("brand ID is required")
	}

	brand, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get brand: %w", err)
	}
	if brand == nil {
		return fmt.Errorf("brand not found")
	}

	return s.repo.SoftDelete(ctx, id)
}

// ListBrands retrieves a list of brands with pagination.
func (s *BrandService) ListBrands(ctx context.Context, limit, offset int) ([]model.Brand, error) {
	brands, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list brands: %w", err)
	}

	return brands, nil
}

// ListAllBrands retrieves all brands.
func (s *BrandService) ListAllBrands(ctx context.Context) ([]model.Brand, error) {
	brands, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list all brands: %w", err)
	}

	return brands, nil
}

// GetActiveBrands retrieves all active brands.
func (s *BrandService) GetActiveBrands(ctx context.Context) ([]model.Brand, error) {
	brands, err := s.repo.GetActiveBrands(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get active brands: %w", err)
	}

	return brands, nil
}

// SearchBrands searches brands by name.
func (s *BrandService) SearchBrands(ctx context.Context, query string, limit int) ([]model.Brand, error) {
	brands, err := s.repo.SearchBrands(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search brands: %w", err)
	}

	return brands, nil
}

// GetBrandCount returns the count of brands.
func (s *BrandService) GetBrandCount(ctx context.Context) (int64, error) {
	count, err := s.repo.Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count brands: %w", err)
	}

	return count, nil
}

// GetBrandWithProductCount retrieves a brand with its product count.
func (s *BrandService) GetBrandWithProductCount(ctx context.Context, id string) (*model.Brand, error) {
	if id == "" {
		return nil, errors.New("brand ID is required")
	}

	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("invalid brand ID format: %w", err)
	}

	brand, err := s.repo.GetBrandWithProductCount(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get brand: %w", err)
	}
	if brand == nil {
		return nil, fmt.Errorf("brand not found")
	}

	return brand, nil
}

// GetBrandsByProductCount retrieves brands sorted by product count.
func (s *BrandService) GetBrandsByProductCount(ctx context.Context, limit int) ([]model.Brand, error) {
	brands, err := s.repo.GetBrandsByProductCount(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get brands by product count: %w", err)
	}

	return brands, nil
}
