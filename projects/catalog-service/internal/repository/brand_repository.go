package repository

import (
	"context"
	"errors"
	"time"

	"catalog-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BrandRepository handles database operations for brands.
type BrandRepository struct {
	db *gorm.DB
}

// NewBrandRepository creates a new BrandRepository.
func NewBrandRepository(db *gorm.DB) *BrandRepository {
	return &BrandRepository{db: db}
}

// Create creates a new brand.
func (r *BrandRepository) Create(ctx context.Context, brand *model.Brand) error {
	if brand.ID == "" {
		brand.ID = uuid.New().String()
	}
	brand.CreatedAt = time.Now()
	brand.UpdatedAt = time.Now()

	return r.db.WithContext(ctx).Create(brand).Error
}

// GetByID retrieves a brand by ID.
func (r *BrandRepository) GetByID(ctx context.Context, id string) (*model.Brand, error) {
	var brand model.Brand
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&brand).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &brand, err
}

// GetBySlug retrieves a brand by slug.
func (r *BrandRepository) GetBySlug(ctx context.Context, slug string) (*model.Brand, error) {
	var brand model.Brand
	err := r.db.WithContext(ctx).
		Where("slug = ? AND deleted_at IS NULL", slug).
		First(&brand).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &brand, err
}

// GetByName retrieves a brand by name.
func (r *BrandRepository) GetByName(ctx context.Context, name string) (*model.Brand, error) {
	var brand model.Brand
	err := r.db.WithContext(ctx).
		Where("LOWER(name) = LOWER(?) AND deleted_at IS NULL", name).
		First(&brand).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &brand, err
}

// Update updates an existing brand.
func (r *BrandRepository) Update(ctx context.Context, brand *model.Brand) error {
	brand.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(brand).Error
}

// SoftDelete performs a soft delete on a brand.
func (r *BrandRepository) SoftDelete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&model.Brand{}).
		Where("id = ?", id).
		Update("deleted_at", time.Now()).Error
}

// ExistsBySlug checks if a brand with the given slug exists, optionally excluding a specific ID.
func (r *BrandRepository) ExistsBySlug(ctx context.Context, slug string, excludeID *string) (bool, error) {
	query := r.db.WithContext(ctx).Model(&model.Brand{}).
		Where("slug = ? AND deleted_at IS NULL", slug)

	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}

	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

// ExistsByName checks if a brand with the given name exists, optionally excluding a specific ID.
func (r *BrandRepository) ExistsByName(ctx context.Context, name string, excludeID *string) (bool, error) {
	query := r.db.WithContext(ctx).Model(&model.Brand{}).
		Where("LOWER(name) = LOWER(?) AND deleted_at IS NULL", name)

	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}

	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

// List retrieves a list of brands with pagination.
func (r *BrandRepository) List(ctx context.Context, limit, offset int) ([]model.Brand, error) {
	var brands []model.Brand

	query := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset)

	err := query.Find(&brands).Error
	return brands, err
}

// ListAll retrieves all brands.
func (r *BrandRepository) ListAll(ctx context.Context) ([]model.Brand, error) {
	var brands []model.Brand
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Order("name ASC").
		Find(&brands).Error
	return brands, err
}

// Count returns the count of brands.
func (r *BrandRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Brand{}).
		Where("deleted_at IS NULL").
		Count(&count).Error
	return count, err
}

// GetActiveBrands retrieves all active brands.
func (r *BrandRepository) GetActiveBrands(ctx context.Context) ([]model.Brand, error) {
	var brands []model.Brand
	err := r.db.WithContext(ctx).
		Where("is_active = true AND deleted_at IS NULL").
		Order("name ASC").
		Find(&brands).Error
	return brands, err
}

// SearchBrands searches brands by name.
func (r *BrandRepository) SearchBrands(ctx context.Context, query string, limit int) ([]model.Brand, error) {
	var brands []model.Brand

	if limit == 0 {
		limit = 20
	}

	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL AND name ILIKE ?", "%"+query+"%").
		Order("name ASC").
		Limit(limit).
		Find(&brands).Error
	return brands, err
}

// GetBrandsByProductCount retrieves brands sorted by product count.
func (r *BrandRepository) GetBrandsByProductCount(ctx context.Context, limit int) ([]model.Brand, error) {
	var brands []model.Brand

	if limit == 0 {
		limit = 10
	}

	err := r.db.WithContext(ctx).
		Select("brands.*, COUNT(products.id) as product_count").
		Joins("LEFT JOIN products ON products.brand_id = brands.id AND products.deleted_at IS NULL").
		Where("brands.deleted_at IS NULL").
		Group("brands.id").
		Order("product_count DESC").
		Limit(limit).
		Find(&brands).Error
	return brands, err
}

// GetBrandWithProductCount retrieves a brand with its product count.
func (r *BrandRepository) GetBrandWithProductCount(ctx context.Context, id string) (*model.Brand, error) {
	var brand model.Brand
	err := r.db.WithContext(ctx).
		Select("brands.*, COUNT(products.id) as product_count").
		Joins("LEFT JOIN products ON products.brand_id = brands.id AND products.deleted_at IS NULL").
		Where("brands.id = ? AND brands.deleted_at IS NULL", id).
		Group("brands.id").
		First(&brand).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &brand, err
}
