package repository

import (
	"context"
	"errors"
	"time"

	"catalog-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TagRepository handles database operations for tags.
type TagRepository struct {
	db *gorm.DB
}

// NewTagRepository creates a new TagRepository.
func NewTagRepository(db *gorm.DB) *TagRepository {
	return &TagRepository{db: db}
}

// Create creates a new tag.
func (r *TagRepository) Create(ctx context.Context, tag *model.Tag) error {
	if tag.ID == "" {
		tag.ID = uuid.New().String()
	}
	tag.CreatedAt = time.Now()

	return r.db.WithContext(ctx).Create(tag).Error
}

// GetByID retrieves a tag by ID.
func (r *TagRepository) GetByID(ctx context.Context, id string) (*model.Tag, error) {
	var tag model.Tag
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&tag).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &tag, err
}

// GetBySlug retrieves a tag by slug.
func (r *TagRepository) GetBySlug(ctx context.Context, slug string) (*model.Tag, error) {
	var tag model.Tag
	err := r.db.WithContext(ctx).
		Where("slug = ?", slug).
		First(&tag).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &tag, err
}

// GetByName retrieves a tag by name.
func (r *TagRepository) GetByName(ctx context.Context, name string) (*model.Tag, error) {
	var tag model.Tag
	err := r.db.WithContext(ctx).
		Where("LOWER(name) = LOWER(?)", name).
		First(&tag).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &tag, err
}

// Update updates an existing tag.
func (r *TagRepository) Update(ctx context.Context, tag *model.Tag) error {
	return r.db.WithContext(ctx).Save(tag).Error
}

// ExistsBySlug checks if a tag with the given slug exists, optionally excluding a specific ID.
func (r *TagRepository) ExistsBySlug(ctx context.Context, slug string, excludeID *string) (bool, error) {
	query := r.db.WithContext(ctx).Model(&model.Tag{}).
		Where("slug = ?", slug)

	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}

	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

// ExistsByName checks if a tag with the given name exists, optionally excluding a specific ID.
func (r *TagRepository) ExistsByName(ctx context.Context, name string, excludeID *string) (bool, error) {
	query := r.db.WithContext(ctx).Model(&model.Tag{}).
		Where("LOWER(name) = LOWER(?)", name)

	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}

	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

// List retrieves a list of tags with pagination.
func (r *TagRepository) List(ctx context.Context, limit, offset int) ([]model.Tag, error) {
	var tags []model.Tag

	query := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset)

	err := query.Find(&tags).Error
	return tags, err
}

// ListAll retrieves all tags.
func (r *TagRepository) ListAll(ctx context.Context) ([]model.Tag, error) {
	var tags []model.Tag
	err := r.db.WithContext(ctx).
		Order("name ASC").
		Find(&tags).Error
	return tags, err
}

// Count returns the count of tags.
func (r *TagRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Tag{}).
		Count(&count).Error
	return count, err
}

// SearchTags searches tags by name.
func (r *TagRepository) SearchTags(ctx context.Context, query string, limit int) ([]model.Tag, error) {
	var tags []model.Tag

	if limit == 0 {
		limit = 20
	}

	err := r.db.WithContext(ctx).
		Where("name ILIKE ?", "%"+query+"%").
		Order("name ASC").
		Limit(limit).
		Find(&tags).Error
	return tags, err
}

// GetTagsByProductCount retrieves tags sorted by product count.
func (r *TagRepository) GetTagsByProductCount(ctx context.Context, limit int) ([]model.Tag, error) {
	var tags []model.Tag

	if limit == 0 {
		limit = 10
	}

	err := r.db.WithContext(ctx).
		Select("tags.*, COUNT(product_tags.product_id) as product_count").
		Joins("LEFT JOIN product_tags ON product_tags.tag_id = tags.id").
		Group("tags.id").
		Order("product_count DESC").
		Limit(limit).
		Find(&tags).Error
	return tags, err
}
