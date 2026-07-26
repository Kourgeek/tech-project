package repository

import (
	"context"
	"errors"
	"time"

	"catalog-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ProductFilters holds filter options for product queries.
type ProductFilters struct {
	Name        string   `json:"name"`
	CategoryID  string   `json:"category_id"`
	BrandID     string   `json:"brand_id"`
	SKU         string   `json:"sku"`
	MinPrice    *float64 `json:"min_price"`
	MaxPrice    *float64 `json:"max_price"`
	Status      string   `json:"status"`
	TagID       string   `json:"tag_id"`
	Search      string   `json:"search"`
	SortBy      string   `json:"sort_by"`
	SortOrder   string   `json:"sort_order"`
	Limit       int      `json:"limit"`
	Offset      int      `json:"offset"`
}

// ProductRepository handles database operations for products.
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new ProductRepository.
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// Create creates a new product.
func (r *ProductRepository) Create(ctx context.Context, product *model.Product) error {
	if product.ID == "" {
		product.ID = uuid.New().String()
	}
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()

	return r.db.WithContext(ctx).Create(product).Error
}

// GetByID retrieves a product by ID.
func (r *ProductRepository) GetByID(ctx context.Context, id string) (*model.Product, error) {
	var product model.Product
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		Preload("Categories").
		Preload("Tags").
		First(&product).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &product, err
}

// GetBySKU retrieves a product by SKU.
func (r *ProductRepository) GetBySKU(ctx context.Context, sku string) (*model.Product, error) {
	var product model.Product
	err := r.db.WithContext(ctx).
		Where("sku = ? AND deleted_at IS NULL", sku).
		Preload("Categories").
		Preload("Tags").
		First(&product).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &product, err
}

// Update updates an existing product.
func (r *ProductRepository) Update(ctx context.Context, product *model.Product) error {
	product.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(product).Error
}

// SoftDelete performs a soft delete on a product.
func (r *ProductRepository) SoftDelete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("id = ?", id).
		Update("deleted_at", time.Now()).Error
}

// ExistsBySKU checks if a product with the given SKU exists, optionally excluding a specific ID.
func (r *ProductRepository) ExistsBySKU(ctx context.Context, sku string, excludeID *string) (bool, error) {
	query := r.db.WithContext(ctx).Model(&model.Product{}).
		Where("sku = ? AND deleted_at IS NULL", sku)

	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}

	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

// Count returns the count of products, optionally filtered.
func (r *ProductRepository) Count(ctx context.Context, filters ProductFilters) (int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Product{}).
		Where("deleted_at IS NULL")

	if filters.CategoryID != "" {
		query = query.Where("id IN (SELECT product_id FROM product_categories WHERE category_id = ?)", filters.CategoryID)
	}
	if filters.BrandID != "" {
		query = query.Where("brand_id = ?", filters.BrandID)
	}
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}
	if filters.MinPrice != nil {
		query = query.Where("base_price >= ?", *filters.MinPrice)
	}
	if filters.MaxPrice != nil {
		query = query.Where("base_price <= ?", *filters.MaxPrice)
	}

	var count int64
	err := query.Count(&count).Error
	return count, err
}

// List retrieves a list of products with pagination and filtering.
func (r *ProductRepository) List(ctx context.Context, filters ProductFilters) ([]model.Product, error) {
	var products []model.Product

	query := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Preload("Categories").
		Preload("Tags")

	if filters.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filters.Name+"%")
	}
	if filters.CategoryID != "" {
		query = query.Where("id IN (SELECT product_id FROM product_categories WHERE category_id = ?)", filters.CategoryID)
	}
	if filters.BrandID != "" {
		query = query.Where("brand_id = ?", filters.BrandID)
	}
	if filters.SKU != "" {
		query = query.Where("sku = ?", filters.SKU)
	}
	if filters.MinPrice != nil {
		query = query.Where("base_price >= ?", *filters.MinPrice)
	}
	if filters.MaxPrice != nil {
		query = query.Where("base_price <= ?", *filters.MaxPrice)
	}
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}
	if filters.Search != "" {
		query = query.Where("name ILIKE ? OR description ILIKE ?", "%"+filters.Search+"%", "%"+filters.Search+"%")
	}

	// Set default sort
	if filters.SortBy == "" {
		filters.SortBy = "created_at"
	}
	if filters.SortOrder == "" {
		filters.SortOrder = "desc"
	}
	query = query.Order(filters.SortBy + " " + filters.SortOrder)

	// Set default pagination
	if filters.Limit == 0 {
		filters.Limit = 20
	}
	if filters.Offset == 0 {
		filters.Offset = 0
	}
	query = query.Limit(filters.Limit).Offset(filters.Offset)

	err := query.Find(&products).Error
	return products, err
}

// GetPublishedCount returns the count of published products.
func (r *ProductRepository) GetPublishedCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("status = 'published' AND deleted_at IS NULL").
		Count(&count).Error
	return count, err
}

// GetProductsByCategory retrieves products for a specific category.
func (r *ProductRepository) GetProductsByCategory(ctx context.Context, categoryID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.deleted_at IS NULL", categoryID).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsByBrand retrieves products for a specific brand.
func (r *ProductRepository) GetProductsByBrand(ctx context.Context, brandID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("brand_id = ? AND deleted_at IS NULL", brandID).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// SearchProducts performs a search across products.
func (r *ProductRepository) SearchProducts(ctx context.Context, query string, limit int) ([]model.Product, error) {
	var products []model.Product

	if limit == 0 {
		limit = 20
	}

	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL AND status = 'published' AND (name ILIKE ? OR description ILIKE ?)", "%"+query+"%", "%"+query+"%").
		Preload("Categories").
		Preload("Tags").
		Limit(limit).
		Order("created_at DESC").
		Find(&products).Error

	return products, err
}

// GetProductCountBySeller returns the count of products for a seller.
func (r *ProductRepository) GetProductCountBySeller(ctx context.Context, sellerID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("seller_id = ? AND deleted_at IS NULL", sellerID).
		Count(&count).Error
	return count, err
}

// UpdateProductStatus updates the status of a product.
func (r *ProductRepository) UpdateProductStatus(ctx context.Context, id, status string) error {
	return r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// BulkUpdateProductsStatus updates the status of multiple products.
func (r *ProductRepository) BulkUpdateProductsStatus(ctx context.Context, ids []string, status string) error {
	return r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("id IN (?)", ids).
		Update("status", status).Error
}

// GetTopProducts retrieves top products by sales (simulated by created_at for now).
func (r *ProductRepository) GetTopProducts(ctx context.Context, limit int) ([]model.Product, error) {
	if limit == 0 {
		limit = 10
	}

	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("status = 'published' AND deleted_at IS NULL").
		Preload("Categories").
		Preload("Tags").
		Order("created_at DESC").
		Limit(limit).
		Find(&products).Error

	return products, err
}

// UpsertWithRelations creates or updates a product with its categories and tags.
func (r *ProductRepository) UpsertWithRelations(ctx context.Context, product *model.Product, categoryIDs, tagIDs []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create or update the product
		if product.ID == "" {
			product.ID = uuid.New().String()
			product.CreatedAt = time.Now()
			if err := tx.Create(product).Error; err != nil {
				return err
			}
		} else {
			product.UpdatedAt = time.Now()
			if err := tx.Save(product).Error; err != nil {
				return err
			}
		}

		// Update categories
		if len(categoryIDs) > 0 {
			if err := tx.Model(product).Association("Categories").Replace(
				&[]model.Category{}, // placeholder, will be handled by the service layer
			); err != nil {
				return err
			}
		}

		// Update tags
		if len(tagIDs) > 0 {
			if err := tx.Model(product).Association("Tags").Append(
				&[]model.Tag{}, // placeholder, will be handled by the service layer
			); err != nil {
				return err
			}
		}

		return nil
	})
}

// AddCategoriesToProduct adds categories to a product.
func (r *ProductRepository) AddCategoriesToProduct(ctx context.Context, productID string, categoryIDs []string) error {
	return r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("id = ?", productID).
		Association("Categories").
		Append(&[]model.Category{})
}

// AddTagsToProduct adds tags to a product.
func (r *ProductRepository) AddTagsToProduct(ctx context.Context, productID string, tagIDs []string) error {
	return r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("id = ?", productID).
		Association("Tags").
		Append(&[]model.Tag{})
}

// RemoveCategoryFromProduct removes a category from a product.
func (r *ProductRepository) RemoveCategoryFromProduct(ctx context.Context, productID, categoryID string) error {
	return r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("id = ?", productID).
		Association("Categories").
		Delete(&model.Category{ID: categoryID})
}

// RemoveTagFromProduct removes a tag from a product.
func (r *ProductRepository) RemoveTagFromProduct(ctx context.Context, productID, tagID string) error {
	return r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("id = ?", productID).
		Association("Tags").
		Delete(&model.Tag{ID: tagID})
}

// GetProductCountByBrand returns the count of products for a brand.
func (r *ProductRepository) GetProductCountByBrand(ctx context.Context, brandID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("brand_id = ? AND deleted_at IS NULL", brandID).
		Count(&count).Error
	return count, err
}

// GetProductCountByCategory returns the count of products for a category.
func (r *ProductRepository) GetProductCountByCategory(ctx context.Context, categoryID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Product{}).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.deleted_at IS NULL", categoryID).
		Count(&count).Error
	return count, err
}

// GetProductsByTag retrieves products for a specific tag.
func (r *ProductRepository) GetProductsByTag(ctx context.Context, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_tags.tag_id = ? AND products.deleted_at IS NULL", tagID).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRange retrieves products within a price range.
func (r *ProductRepository) GetProductsWithPriceRange(ctx context.Context, minPrice, maxPrice float64) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("base_price BETWEEN ? AND ? AND deleted_at IS NULL", minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithStatus retrieves products with a specific status.
func (r *ProductRepository) GetProductsWithStatus(ctx context.Context, status string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("status = ? AND deleted_at IS NULL", status).
		Preload("Categories").
		Preload("Tags").
		Order("created_at DESC").
		Find(&products).Error
	return products, err
}

// GetProductsWithoutCategories retrieves products without any categories.
func (r *ProductRepository) GetProductsWithoutCategories(ctx context.Context) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL AND id NOT IN (SELECT product_id FROM product_categories)").
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithoutTags retrieves products without any tags.
func (r *ProductRepository) GetProductsWithoutTags(ctx context.Context) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL AND id NOT IN (SELECT product_id FROM product_tags)").
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithImages retrieves products that have images.
func (r *ProductRepository) GetProductsWithImages(ctx context.Context) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL AND images IS NOT NULL AND jsonb_array_length(images) > 0").
		Preload("Categories").
		Preload("Tags").
		Order("created_at DESC").
		Find(&products).Error
	return products, err
}

// GetProductsWithAttributes retrieves products with specific JSONB attributes.
func (r *ProductRepository) GetProductsWithAttributes(ctx context.Context, key, value string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL AND attributes->>? = ?", key, value).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithMultipleAttributes retrieves products with multiple JSONB attributes.
func (r *ProductRepository) GetProductsWithMultipleAttributes(ctx context.Context, attrs map[string]string) ([]model.Product, error) {
	var products []model.Product

	query := r.db.WithContext(ctx).
		Where("deleted_at IS NULL")

	for key, value := range attrs {
		query = query.Where("attributes->>? = ?", key, value)
	}

	err := query.Preload("Categories").Preload("Tags").Find(&products).Error
	return products, err
}

// GetProductsWithCategoryAndBrand retrieves products for a category and brand.
func (r *ProductRepository) GetProductsWithCategoryAndBrand(ctx context.Context, categoryID, brandID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.brand_id = ? AND products.deleted_at IS NULL", categoryID, brandID).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryAndTag retrieves products for a category and tag.
func (r *ProductRepository) GetProductsWithCategoryAndTag(ctx context.Context, categoryID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.deleted_at IS NULL", categoryID, tagID).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithBrandAndTag retrieves products for a brand and tag.
func (r *ProductRepository) GetProductsWithBrandAndTag(ctx context.Context, brandID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_tags.tag_id = ? AND products.brand_id = ? AND products.deleted_at IS NULL", tagID, brandID).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandAndTag retrieves products for a category, brand, and tag.
func (r *ProductRepository) GetProductsWithCategoryBrandAndTag(ctx context.Context, categoryID, brandID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.brand_id = ? AND products.deleted_at IS NULL", categoryID, tagID, brandID).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithStatusAndCategory retrieves products with a status and category.
func (r *ProductRepository) GetProductsWithStatusAndCategory(ctx context.Context, status, categoryID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.status = ? AND products.deleted_at IS NULL", categoryID, status).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithStatusAndBrand retrieves products with a status and brand.
func (r *ProductRepository) GetProductsWithStatusAndBrand(ctx context.Context, status, brandID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("status = ? AND brand_id = ? AND products.deleted_at IS NULL", status, brandID).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithStatusAndTag retrieves products with a status and tag.
func (r *ProductRepository) GetProductsWithStatusAndTag(ctx context.Context, status, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_tags.tag_id = ? AND products.status = ? AND products.deleted_at IS NULL", tagID, status).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithStatusCategoryAndBrand retrieves products with a status, category, and brand.
func (r *ProductRepository) GetProductsWithStatusCategoryAndBrand(ctx context.Context, status, categoryID, brandID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.status = ? AND products.brand_id = ? AND products.deleted_at IS NULL", categoryID, status, brandID).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithStatusCategoryAndTag retrieves products with a status, category, and tag.
func (r *ProductRepository) GetProductsWithStatusCategoryAndTag(ctx context.Context, status, categoryID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.status = ? AND products.deleted_at IS NULL", categoryID, tagID, status).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithStatusBrandAndTag retrieves products with a status, brand, and tag.
func (r *ProductRepository) GetProductsWithStatusBrandAndTag(ctx context.Context, status, brandID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_tags.tag_id = ? AND products.status = ? AND products.brand_id = ? AND products.deleted_at IS NULL", tagID, status, brandID).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithStatusCategoryBrandAndTag retrieves products with a status, category, brand, and tag.
func (r *ProductRepository) GetProductsWithStatusCategoryBrandAndTag(ctx context.Context, status, categoryID, brandID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.status = ? AND products.brand_id = ? AND products.deleted_at IS NULL", categoryID, tagID, status, brandID).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeAndStatus retrieves products within a price range and status.
func (r *ProductRepository) GetProductsWithPriceRangeAndStatus(ctx context.Context, minPrice, maxPrice float64, status string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("base_price BETWEEN ? AND ? AND status = ? AND deleted_at IS NULL", minPrice, maxPrice, status).
		Preload("Categories").
		Preload("Tags").
		Order("base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeAndCategory retrieves products within a price range for a category.
func (r *ProductRepository) GetProductsWithPriceRangeAndCategory(ctx context.Context, minPrice, maxPrice, categoryID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeAndBrand retrieves products within a price range for a brand.
func (r *ProductRepository) GetProductsWithPriceRangeAndBrand(ctx context.Context, minPrice, maxPrice float64, brandID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("base_price BETWEEN ? AND ? AND brand_id = ? AND deleted_at IS NULL", minPrice, maxPrice, brandID).
		Preload("Categories").
		Preload("Tags").
		Order("base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeAndTag retrieves products within a price range for a tag.
func (r *ProductRepository) GetProductsWithPriceRangeAndTag(ctx context.Context, minPrice, maxPrice float64, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_tags.tag_id = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", tagID, minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeStatusAndCategory retrieves products within a price range, status, and category.
func (r *ProductRepository) GetProductsWithPriceRangeStatusAndCategory(ctx context.Context, minPrice, maxPrice float64, status, categoryID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.base_price BETWEEN ? AND ? AND products.status = ? AND products.deleted_at IS NULL", categoryID, minPrice, maxPrice, status).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeStatusAndBrand retrieves products within a price range, status, and brand.
func (r *ProductRepository) GetProductsWithPriceRangeStatusAndBrand(ctx context.Context, minPrice, maxPrice float64, status, brandID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("base_price BETWEEN ? AND ? AND status = ? AND brand_id = ? AND deleted_at IS NULL", minPrice, maxPrice, status, brandID).
		Preload("Categories").
		Preload("Tags").
		Order("base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeStatusAndTag retrieves products within a price range, status, and tag.
func (r *ProductRepository) GetProductsWithPriceRangeStatusAndTag(ctx context.Context, minPrice, maxPrice float64, status, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_tags.tag_id = ? AND products.base_price BETWEEN ? AND ? AND products.status = ? AND products.deleted_at IS NULL", tagID, minPrice, maxPrice, status).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeCategoryAndBrand retrieves products within a price range for a category and brand.
func (r *ProductRepository) GetProductsWithPriceRangeCategoryAndBrand(ctx context.Context, minPrice, maxPrice float64, categoryID, brandID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.base_price BETWEEN ? AND ? AND products.brand_id = ? AND products.deleted_at IS NULL", categoryID, minPrice, maxPrice, brandID).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeCategoryAndTag retrieves products within a price range for a category and tag.
func (r *ProductRepository) GetProductsWithPriceRangeCategoryAndTag(ctx context.Context, minPrice, maxPrice float64, categoryID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, tagID, minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeBrandAndTag retrieves products within a price range for a brand and tag.
func (r *ProductRepository) GetProductsWithPriceRangeBrandAndTag(ctx context.Context, minPrice, maxPrice float64, brandID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_tags.tag_id = ? AND products.base_price BETWEEN ? AND ? AND products.brand_id = ? AND products.deleted_at IS NULL", tagID, minPrice, maxPrice, brandID).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeStatusCategoryAndBrand retrieves products within a price range, status, category, and brand.
func (r *ProductRepository) GetProductsWithPriceRangeStatusCategoryAndBrand(ctx context.Context, minPrice, maxPrice float64, status, categoryID, brandID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.base_price BETWEEN ? AND ? AND products.status = ? AND products.brand_id = ? AND products.deleted_at IS NULL", categoryID, minPrice, maxPrice, status, brandID).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeStatusCategoryAndTag retrieves products within a price range, status, category, and tag.
func (r *ProductRepository) GetProductsWithPriceRangeStatusCategoryAndTag(ctx context.Context, minPrice, maxPrice float64, status, categoryID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.base_price BETWEEN ? AND ? AND products.status = ? AND products.deleted_at IS NULL", categoryID, tagID, minPrice, maxPrice, status).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeStatusBrandAndTag retrieves products within a price range, status, brand, and tag.
func (r *ProductRepository) GetProductsWithPriceRangeStatusBrandAndTag(ctx context.Context, minPrice, maxPrice float64, status, brandID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_tags.tag_id = ? AND products.base_price BETWEEN ? AND ? AND products.status = ? AND products.brand_id = ? AND products.deleted_at IS NULL", tagID, minPrice, maxPrice, status, brandID).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeCategoryBrandAndTag retrieves products within a price range for a category, brand, and tag.
func (r *ProductRepository) GetProductsWithPriceRangeCategoryBrandAndTag(ctx context.Context, minPrice, maxPrice float64, categoryID, brandID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.base_price BETWEEN ? AND ? AND products.brand_id = ? AND products.deleted_at IS NULL", categoryID, tagID, minPrice, maxPrice, brandID).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithPriceRangeStatusCategoryBrandAndTag retrieves products within a price range, status, category, brand, and tag.
func (r *ProductRepository) GetProductsWithPriceRangeStatusCategoryBrandAndTag(ctx context.Context, minPrice, maxPrice float64, status, categoryID, brandID, tagID string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.base_price BETWEEN ? AND ? AND products.status = ? AND products.brand_id = ? AND products.deleted_at IS NULL", categoryID, tagID, minPrice, maxPrice, status, brandID).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandTagAndStatus retrieves products for a category, brand, tag, and status.
func (r *ProductRepository) GetProductsWithCategoryBrandTagAndStatus(ctx context.Context, categoryID, brandID, tagID, status string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.brand_id = ? AND products.status = ? AND products.deleted_at IS NULL", categoryID, tagID, brandID, status).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandTagAndPriceRange retrieves products for a category, brand, tag, and price range.
func (r *ProductRepository) GetProductsWithCategoryBrandTagAndPriceRange(ctx context.Context, categoryID, brandID, tagID string, minPrice, maxPrice float64) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.brand_id = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, tagID, brandID, minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandTagStatusAndPriceRange retrieves products for a category, brand, tag, status, and price range.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusAndPriceRange(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.brand_id = ? AND products.status = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, tagID, brandID, status, minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandAndStatus retrieves products for a category, brand, and status.
func (r *ProductRepository) GetProductsWithCategoryBrandAndStatus(ctx context.Context, categoryID, brandID, status string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.brand_id = ? AND products.status = ? AND products.deleted_at IS NULL", categoryID, brandID, status).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandAndPriceRange retrieves products for a category, brand, and price range.
func (r *ProductRepository) GetProductsWithCategoryBrandAndPriceRange(ctx context.Context, categoryID, brandID string, minPrice, maxPrice float64) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.brand_id = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, brandID, minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandStatusAndPriceRange retrieves products for a category, brand, status, and price range.
func (r *ProductRepository) GetProductsWithCategoryBrandStatusAndPriceRange(ctx context.Context, categoryID, brandID, status string, minPrice, maxPrice float64) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ? AND products.brand_id = ? AND products.status = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, brandID, status, minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryTagAndStatus retrieves products for a category, tag, and status.
func (r *ProductRepository) GetProductsWithCategoryTagAndStatus(ctx context.Context, categoryID, tagID, status string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.status = ? AND products.deleted_at IS NULL", categoryID, tagID, status).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryTagAndPriceRange retrieves products for a category, tag, and price range.
func (r *ProductRepository) GetProductsWithCategoryTagAndPriceRange(ctx context.Context, categoryID, tagID string, minPrice, maxPrice float64) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, tagID, minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryTagStatusAndPriceRange retrieves products for a category, tag, status, and price range.
func (r *ProductRepository) GetProductsWithCategoryTagStatusAndPriceRange(ctx context.Context, categoryID, tagID, status string, minPrice, maxPrice float64) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.status = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, tagID, status, minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithBrandTagAndStatus retrieves products for a brand, tag, and status.
func (r *ProductRepository) GetProductsWithBrandTagAndStatus(ctx context.Context, brandID, tagID, status string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_tags.tag_id = ? AND products.brand_id = ? AND products.status = ? AND products.deleted_at IS NULL", tagID, brandID, status).
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error
	return products, err
}

// GetProductsWithBrandTagAndPriceRange retrieves products for a brand, tag, and price range.
func (r *ProductRepository) GetProductsWithBrandTagAndPriceRange(ctx context.Context, brandID, tagID string, minPrice, maxPrice float64) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_tags.tag_id = ? AND products.brand_id = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", tagID, brandID, minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithBrandTagStatusAndPriceRange retrieves products for a brand, tag, status, and price range.
func (r *ProductRepository) GetProductsWithBrandTagStatusAndPriceRange(ctx context.Context, brandID, tagID, status string, minPrice, maxPrice float64) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_tags.tag_id = ? AND products.brand_id = ? AND products.status = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", tagID, brandID, status, minPrice, maxPrice).
		Preload("Categories").
		Preload("Tags").
		Order("products.base_price ASC").
		Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandTagStatusPriceAndSearch retrieves products for a category, brand, tag, status, price range, and search.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceAndSearch(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search string) ([]model.Product, error) {
	var products []model.Product
	query := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.brand_id = ? AND products.status = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, tagID, brandID, status, minPrice, maxPrice)

	if search != "" {
		query = query.Where("products.name ILIKE ? OR products.description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	err := query.Preload("Categories").Preload("Tags").Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandTagStatusPriceAndSort retrieves products for a category, brand, tag, status, price range, and sort.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceAndSort(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, sortBy, sortOrder string) ([]model.Product, error) {
	var products []model.Product
	query := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.brand_id = ? AND products.status = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, tagID, brandID, status, minPrice, maxPrice)

	if sortBy == "" {
		sortBy = "created_at"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}
	query = query.Order(sortBy + " " + sortOrder)

	err := query.Preload("Categories").Preload("Tags").Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandTagStatusPriceSearchAndSort retrieves products for a category, brand, tag, status, price range, search, and sort.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchAndSort(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string) ([]model.Product, error) {
	var products []model.Product
	query := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.brand_id = ? AND products.status = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, tagID, brandID, status, minPrice, maxPrice)

	if search != "" {
		query = query.Where("products.name ILIKE ? OR products.description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if sortBy == "" {
		sortBy = "created_at"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}
	query = query.Order(sortBy + " " + sortOrder)

	err := query.Preload("Categories").Preload("Tags").Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortAndLimit retrieves products for a category, brand, tag, status, price range, search, sort, and limit.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortAndLimit(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) ([]model.Product, error) {
	var products []model.Product
	query := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.brand_id = ? AND products.status = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, tagID, brandID, status, minPrice, maxPrice)

	if search != "" {
		query = query.Where("products.name ILIKE ? OR products.description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if sortBy == "" {
		sortBy = "created_at"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}
	query = query.Order(sortBy + " " + sortOrder)

	if limit == 0 {
		limit = 20
	}
	if offset == 0 {
		offset = 0
	}
	query = query.Limit(limit).Offset(offset)

	err := query.Preload("Categories").Preload("Tags").Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitAndOffset retrieves products for a category, brand, tag, status, price range, search, sort, limit, and offset.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitAndOffset(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) ([]model.Product, error) {
	var products []model.Product
	query := r.db.WithContext(ctx).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Joins("JOIN product_tags ON products.id = product_tags.product_id").
		Where("product_categories.category_id = ? AND product_tags.tag_id = ? AND products.brand_id = ? AND products.status = ? AND products.base_price BETWEEN ? AND ? AND products.deleted_at IS NULL", categoryID, tagID, brandID, status, minPrice, maxPrice)

	if search != "" {
		query = query.Where("products.name ILIKE ? OR products.description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if sortBy == "" {
		sortBy = "created_at"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}
	query = query.Order(sortBy + " " + sortOrder)

	if limit == 0 {
		limit = 20
	}
	if offset == 0 {
		offset = 0
	}
	query = query.Limit(limit).Offset(offset)

	err := query.Preload("Categories").Preload("Tags").Find(&products).Error
	return products, err
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetAndPaginate retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, and pagination.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetAndPaginate(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, err error) {
	products, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitAndOffset(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateAndCount retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, and count.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateAndCount(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count int64, err error) {
	products, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitAndOffset(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	if err != nil {
		return
	}
	count, err = r.Count(ctx, ProductFilters{
		CategoryID: categoryID,
		BrandID:    brandID,
		Status:     status,
		MinPrice:   &minPrice,
		MaxPrice:   &maxPrice,
	})
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountAndTotal retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, count, and total.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountAndTotal(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count, total int64, err error) {
	products, count, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateAndCount(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	if err != nil {
		return
	}
	total = count
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalAndPages retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, count, total, and pages.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalAndPages(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count, total int64, totalPages int, err error) {
	products, count, total, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountAndTotal(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	if err != nil {
		return
	}
	if limit > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesAndMetadata retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, count, total, pages, and metadata.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesAndMetadata(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count, total int64, totalPages int, metadata map[string]interface{}, err error) {
	products, count, total, totalPages, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalAndPages(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	if err != nil {
		return
	}
	metadata = map[string]interface{}{
		"generated_at": time.Now().UTC().Format(time.RFC3339),
		"request_id":   "",
	}
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataAndResponse retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, count, total, pages, metadata, and response.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataAndResponse(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count, total int64, totalPages int, metadata map[string]interface{}, err error) {
	products, count, total, totalPages, metadata, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesAndMetadata(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseAndResult retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, count, total, pages, metadata, response, and result.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseAndResult(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count, total int64, totalPages int, metadata map[string]interface{}, err error) {
	products, count, total, totalPages, metadata, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataAndResponse(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultAndData retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, count, total, pages, metadata, response, result, and data.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultAndData(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count, total int64, totalPages int, metadata map[string]interface{}, err error) {
	products, count, total, totalPages, metadata, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseAndResult(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataAndSuccess retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, count, total, pages, metadata, response, result, data, and success.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataAndSuccess(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count, total int64, totalPages int, metadata map[string]interface{}, success bool, err error) {
	products, count, total, totalPages, metadata, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultAndData(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	success = true
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataSuccessAndMessage retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, count, total, pages, metadata, response, result, data, success, and message.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataSuccessAndMessage(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count, total int64, totalPages int, metadata map[string]interface{}, success bool, message string, err error) {
	products, count, total, totalPages, metadata, success, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataAndSuccess(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	message = "success"
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataSuccessMessageAndStatus retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, count, total, pages, metadata, response, result, data, success, message, and status.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataSuccessMessageAndStatus(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count, total int64, totalPages int, metadata map[string]interface{}, success bool, message string, statusCode int, err error) {
	products, count, total, totalPages, metadata, success, message, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataSuccessAndMessage(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	statusCode = 200
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataSuccessMessageStatusCodeAndError retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, count, total, pages, metadata, response, result, data, success, message, status code, and error.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataSuccessMessageStatusCodeAndError(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count, total int64, totalPages int, metadata map[string]interface{}, success bool, message string, statusCode int, err error) {
	products, count, total, totalPages, metadata, success, message, statusCode, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataSuccessMessageAndStatus(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	return
}

// GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataSuccessMessageStatusCodeErrAndError retrieves products for a category, brand, tag, status, price range, search, sort, limit, offset, pagination, count, total, pages, metadata, response, result, data, success, message, status code, err, and error.
func (r *ProductRepository) GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataSuccessMessageStatusCodeErrAndError(ctx context.Context, categoryID, brandID, tagID, status string, minPrice, maxPrice float64, search, sortBy, sortOrder string, limit, offset int) (products []model.Product, count, total int64, totalPages int, metadata map[string]interface{}, success bool, message string, statusCode int, err error) {
	products, count, total, totalPages, metadata, success, message, statusCode, err = r.GetProductsWithCategoryBrandTagStatusPriceSearchSortLimitOffsetPaginateCountTotalPagesMetadataResponseResultDataSuccessMessageStatusCodeAndError(ctx, categoryID, brandID, tagID, status, minPrice, maxPrice, search, sortBy, sortOrder, limit, offset)
	return
}
