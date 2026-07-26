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

// CategoryService handles business logic for categories.
type CategoryService struct {
	repo *repository.CategoryRepository
}

// NewCategoryService creates a new CategoryService.
func NewCategoryService(repo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

// CreateCategory creates a new category.
func (s *CategoryService) CreateCategory(ctx context.Context, input *model.Category) (*model.Category, error) {
	if input.Name == "" {
		return nil, errors.New("category name is required")
	}

	// Check if slug already exists
	exists, err := s.repo.ExistsBySlug(ctx, input.Slug, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to check slug: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("category with slug '%s' already exists", input.Slug)
	}

	// Set slug if not provided
	if input.Slug == "" {
		input.Slug = generateSlug(input.Name)
	}

	// Handle parent category
	if input.ParentID != nil && *input.ParentID != "" {
		parent, err := s.repo.GetByID(ctx, *input.ParentID)
		if err != nil {
			return nil, fmt.Errorf("failed to get parent category: %w", err)
		}
		if parent == nil {
			return nil, fmt.Errorf("parent category not found")
		}
		if parent.DeletedAt != nil {
			return nil, fmt.Errorf("parent category is deleted")
		}

		input.Level = parent.Level + 1
		input.Path = parent.Path + input.Slug + "/"
	} else {
		input.ParentID = nil
		input.Level = 0
		input.Path = "/"
	}

	if err := s.repo.Create(ctx, input); err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	return input, nil
}

// GetCategoryByID retrieves a category by ID.
func (s *CategoryService) GetCategoryByID(ctx context.Context, id string) (*model.Category, error) {
	if id == "" {
		return nil, errors.New("category ID is required")
	}

	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("invalid category ID format: %w", err)
	}

	cat, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}
	if cat == nil {
		return nil, fmt.Errorf("category not found")
	}

	return cat, nil
}

// GetCategoryBySlug retrieves a category by slug.
func (s *CategoryService) GetCategoryBySlug(ctx context.Context, slug string) (*model.Category, error) {
	if slug == "" {
		return nil, errors.New("category slug is required")
	}

	cat, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}
	if cat == nil {
		return nil, fmt.Errorf("category not found")
	}

	return cat, nil
}

// UpdateCategory updates an existing category.
func (s *CategoryService) UpdateCategory(ctx context.Context, id string, input *model.Category) (*model.Category, error) {
	if id == "" {
		return nil, errors.New("category ID is required")
	}

	cat, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}
	if cat == nil {
		return nil, fmt.Errorf("category not found")
	}

	// Update fields
	if input.Name != "" {
		cat.Name = input.Name
	}
	if input.Slug != "" {
		newSlug := input.Slug
		if newSlug != cat.Slug {
			exists, err := s.repo.ExistsBySlug(ctx, newSlug, &id)
			if err != nil {
				return nil, fmt.Errorf("failed to check slug: %w", err)
			}
			if exists {
				return nil, fmt.Errorf("category with slug '%s' already exists", newSlug)
			}
			cat.Slug = newSlug
		}
	}
	if input.ParentID != nil {
		if *input.ParentID == id {
			return nil, fmt.Errorf("category cannot be its own parent")
		}

		// Check for circular reference
		if input.ParentID != nil && *input.ParentID != "" {
			parent, err := s.repo.GetByID(ctx, *input.ParentID)
			if err != nil {
				return nil, fmt.Errorf("failed to get parent category: %w", err)
			}
			if parent == nil {
				return nil, fmt.Errorf("parent category not found")
			}
			if parent.DeletedAt != nil {
				return nil, fmt.Errorf("parent category is deleted")
			}

			// Check if the parent is a child of this category (circular reference)
			if err := s.checkCircularReference(ctx, id, *input.ParentID); err != nil {
				return nil, err
			}

			cat.Level = parent.Level + 1
			cat.Path = parent.Path + cat.Slug + "/"
		} else {
			cat.ParentID = nil
			cat.Level = 0
			cat.Path = "/"
		}
	}
	if input.IsActive != cat.IsActive {
		cat.IsActive = input.IsActive
	}

	if err := s.repo.Update(ctx, cat); err != nil {
		return nil, fmt.Errorf("failed to update category: %w", err)
	}

	return cat, nil
}

// SoftDeleteCategory performs a soft delete on a category.
func (s *CategoryService) SoftDeleteCategory(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("category ID is required")
	}

	cat, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get category: %w", err)
	}
	if cat == nil {
		return fmt.Errorf("category not found")
	}

	hasChildren, err := s.repo.HasChildren(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to check children: %w", err)
	}
	if hasChildren {
		return fmt.Errorf("cannot delete category with children")
	}

	return s.repo.SoftDelete(ctx, id)
}

// GetCategoryTree retrieves the full category tree.
func (s *CategoryService) GetCategoryTree(ctx context.Context) ([]model.CategoryTree, error) {
	tree, err := s.repo.GetTree(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get category tree: %w", err)
	}

	return tree, nil
}

// GetChildCategories retrieves all children of a category.
func (s *CategoryService) GetChildCategories(ctx context.Context, parentID string) ([]model.Category, error) {
	if parentID != "" {
		if _, err := uuid.Parse(parentID); err != nil {
			return nil, fmt.Errorf("invalid parent ID format: %w", err)
		}
	}

	children, err := s.repo.GetChildren(ctx, parentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get children: %w", err)
	}

	return children, nil
}

// ListCategories retrieves a list of categories with pagination.
func (s *CategoryService) ListCategories(ctx context.Context, parentID *string, limit, offset int) ([]model.Category, error) {
	if parentID != nil && *parentID != "" {
		if _, err := uuid.Parse(*parentID); err != nil {
			return nil, fmt.Errorf("invalid parent ID format: %w", err)
		}
	}

	categories, err := s.repo.List(ctx, parentID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list categories: %w", err)
	}

	return categories, nil
}

// GetActiveCategories retrieves all active categories.
func (s *CategoryService) GetActiveCategories(ctx context.Context) ([]model.Category, error) {
	categories, err := s.repo.GetActiveCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get active categories: %w", err)
	}

	return categories, nil
}

// GetCategoryCount returns the count of categories.
func (s *CategoryService) GetCategoryCount(ctx context.Context, parentID *string) (int64, error) {
	count, err := s.repo.Count(ctx, parentID)
	if err != nil {
		return 0, fmt.Errorf("failed to count categories: %w", err)
	}

	return count, nil
}

// checkCircularReference checks if moving a category would create a circular reference.
func (s *CategoryService) checkCircularReference(ctx context.Context, categoryID, parentID string) error {
	if categoryID == parentID {
		return fmt.Errorf("category cannot be its own parent")
	}

	parent, err := s.repo.GetByID(ctx, parentID)
	if err != nil || parent == nil {
		return nil
	}

	if parent.ParentID != nil && *parent.ParentID != "" {
		return s.checkCircularReference(ctx, categoryID, *parent.ParentID)
	}

	return nil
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
