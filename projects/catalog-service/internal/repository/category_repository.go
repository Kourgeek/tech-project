package repository

import (
	"context"
	"errors"
	"time"

	"catalog-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CategoryRepository handles database operations for categories.
type CategoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new CategoryRepository.
func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// Create creates a new category.
func (r *CategoryRepository) Create(ctx context.Context, cat *model.Category) error {
	if cat.ID == "" {
		cat.ID = uuid.New().String()
	}
	cat.CreatedAt = time.Now()
	cat.UpdatedAt = time.Now()

	return r.db.WithContext(ctx).Create(cat).Error
}

// GetByID retrieves a category by ID.
func (r *CategoryRepository) GetByID(ctx context.Context, id string) (*model.Category, error) {
	var cat model.Category
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&cat).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &cat, err
}

// GetBySlug retrieves a category by slug.
func (r *CategoryRepository) GetBySlug(ctx context.Context, slug string) (*model.Category, error) {
	var cat model.Category
	err := r.db.WithContext(ctx).
		Where("slug = ? AND deleted_at IS NULL", slug).
		First(&cat).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &cat, err
}

// Update updates an existing category.
func (r *CategoryRepository) Update(ctx context.Context, cat *model.Category) error {
	cat.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(cat).Error
}

// SoftDelete performs a soft delete on a category.
func (r *CategoryRepository) SoftDelete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&model.Category{}).
		Where("id = ?", id).
		Update("deleted_at", time.Now()).Error
}

// ExistsBySlug checks if a category with the given slug exists, optionally excluding a specific ID.
func (r *CategoryRepository) ExistsBySlug(ctx context.Context, slug string, excludeID *string) (bool, error) {
	query := r.db.WithContext(ctx).Model(&model.Category{}).
		Where("slug = ? AND deleted_at IS NULL", slug)

	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}

	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

// Count returns the count of categories, optionally filtered by parent_id.
func (r *CategoryRepository) Count(ctx context.Context, parentID *string) (int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Category{}).
		Where("deleted_at IS NULL")

	if parentID != nil {
		query = query.Where("parent_id = ?", *parentID)
	}

	var count int64
	err := query.Count(&count).Error
	return count, err
}

// List retrieves a list of categories with pagination.
func (r *CategoryRepository) List(ctx context.Context, parentID *string, limit, offset int) ([]model.Category, error) {
	var categories []model.Category

	query := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset)

	if parentID != nil {
		query = query.Where("parent_id = ?", *parentID)
	}

	err := query.Find(&categories).Error
	return categories, err
}

// GetTree retrieves the full category tree.
func (r *CategoryRepository) GetTree(ctx context.Context) ([]model.CategoryTree, error) {
	var categories []model.Category
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Order("path ASC").
		Find(&categories).Error
	if err != nil {
		return nil, err
	}

	return buildCategoryTree(categories), nil
}

// GetActiveCategories retrieves all active categories.
func (r *CategoryRepository) GetActiveCategories(ctx context.Context) ([]model.Category, error) {
	var categories []model.Category
	err := r.db.WithContext(ctx).
		Where("is_active = true AND deleted_at IS NULL").
		Order("path ASC").
		Find(&categories).Error
	return categories, err
}

// HasChildren checks if a category has any children.
func (r *CategoryRepository) HasChildren(ctx context.Context, categoryID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Category{}).
		Where("parent_id = ? AND deleted_at IS NULL", categoryID).
		Count(&count).Error
	return count > 0, err
}

// GetChildren retrieves all children of a category.
func (r *CategoryRepository) GetChildren(ctx context.Context, parentID string) ([]model.Category, error) {
	var categories []model.Category
	err := r.db.WithContext(ctx).
		Where("parent_id = ? AND deleted_at IS NULL", parentID).
		Order("path ASC").
		Find(&categories).Error
	return categories, err
}

// buildCategoryTree builds a tree structure from a flat list of categories.
func buildCategoryTree(categories []model.Category) []model.CategoryTree {
	// Map to store all categories by ID
	catMap := make(map[string]*model.CategoryTree)
	var roots []model.CategoryTree

	for i := range categories {
		cat := &model.CategoryTree{
			ID:     categories[i].ID,
			Name:   categories[i].Name,
			Slug:   categories[i].Slug,
			Level:  categories[i].Level,
			Path:   categories[i].Path,
		}
		catMap[cat.ID] = cat
	}

	// Build tree
	for i := range categories {
		cat := catMap[categories[i].ID]
		if categories[i].ParentID == nil || *categories[i].ParentID == "" {
			roots = append(roots, *cat)
		} else {
			if parent, ok := catMap[*categories[i].ParentID]; ok {
				parent.Children = append(parent.Children, *cat)
			}
		}
	}

	return roots
}
