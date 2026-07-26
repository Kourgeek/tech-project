package repository

import (
	"context"
	"testing"

	"catalog-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB creates an in-memory SQLite database for testing.
func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	// Auto-migrate the schema
	err = db.AutoMigrate(
		&model.Category{},
		&model.Brand{},
		&model.Product{},
	)
	if err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	return db
}

// setupTestDBWithCategories creates a test DB with categories.
func setupTestDBWithCategories(t *testing.T) (*gorm.DB, *CategoryRepository) {
	t.Helper()

	db := setupTestDB(t)
	repo := NewCategoryRepository(db)
	return db, repo
}

func TestCategoryRepository_Create(t *testing.T) {
	db, repo := setupTestDBWithCategories(t)

	ctx := context.Background()

	// Create a root category
	cat := &model.Category{
		Name:     "Electronics",
		Slug:     "electronics",
		Level:    0,
		Path:     "/",
		IsActive: true,
	}

	err := repo.Create(ctx, cat)
	if err != nil {
		t.Fatalf("failed to create category: %v", err)
	}

	// Verify it was created
	var count int64
	db.Model(&model.Category{}).Count(&count)
	if count != 1 {
		t.Errorf("expected 1 category, got %d", count)
	}

	// Verify the ID was generated
	if cat.ID == "" {
		t.Error("expected category ID to be generated")
	}
}

func TestCategoryRepository_GetByID(t *testing.T) {
	db, repo := setupTestDBWithCategories(t)

	ctx := context.Background()

	// Create a category
	cat := &model.Category{
		Name:     "Books",
		Slug:     "books",
		Level:    0,
		Path:     "/",
		IsActive: true,
	}
	repo.Create(ctx, cat)

	// Get by ID
	result, err := repo.GetByID(ctx, cat.ID)
	if err != nil {
		t.Fatalf("failed to get category: %v", err)
	}

	if result == nil {
		t.Fatal("expected category to be found")
	}

	if result.Name != "Books" {
		t.Errorf("expected name 'Books', got '%s'", result.Name)
	}
}

func TestCategoryRepository_GetBySlug(t *testing.T) {
	db, repo := setupTestDBWithCategories(t)

	ctx := context.Background()

	// Create a category
	cat := &model.Category{
		Name:     "Clothing",
		Slug:     "clothing",
		Level:    0,
		Path:     "/",
		IsActive: true,
	}
	repo.Create(ctx, cat)

	// Get by slug
	result, err := repo.GetBySlug(ctx, "clothing")
	if err != nil {
		t.Fatalf("failed to get category by slug: %v", err)
	}

	if result == nil {
		t.Fatal("expected category to be found")
	}

	if result.Name != "Clothing" {
		t.Errorf("expected name 'Clothing', got '%s'", result.Name)
	}
}

func TestCategoryRepository_Update(t *testing.T) {
	db, repo := setupTestDBWithCategories(t)

	ctx := context.Background()

	// Create a category
	cat := &model.Category{
		Name:     "Food",
		Slug:     "food",
		Level:    0,
		Path:     "/",
		IsActive: true,
	}
	repo.Create(ctx, cat)

	// Update the category
	cat.Name = "Grocery"
	cat.IsActive = false

	err := repo.Update(ctx, cat)
	if err != nil {
		t.Fatalf("failed to update category: %v", err)
	}

	// Verify the update
	result, err := repo.GetByID(ctx, cat.ID)
	if err != nil {
		t.Fatalf("failed to get category: %v", err)
	}

	if result.Name != "Grocery" {
		t.Errorf("expected name 'Grocery', got '%s'", result.Name)
	}

	if result.IsActive {
		t.Error("expected IsActive to be false")
	}
}

func TestCategoryRepository_SoftDelete(t *testing.T) {
	db, repo := setupTestDBWithCategories(t)

	ctx := context.Background()

	// Create a category
	cat := &model.Category{
		Name:     "Toys",
		Slug:     "toys",
		Level:    0,
		Path:     "/",
		IsActive: true,
	}
	repo.Create(ctx, cat)

	// Soft delete
	err := repo.SoftDelete(ctx, cat.ID)
	if err != nil {
		t.Fatalf("failed to soft delete category: %v", err)
	}

	// Verify it's no longer returned
	result, err := repo.GetByID(ctx, cat.ID)
	if err != nil {
		t.Fatalf("failed to get category: %v", err)
	}

	if result != nil {
		t.Error("expected category to be deleted")
	}
}

func TestCategoryRepository_List(t *testing.T) {
	db, repo := setupTestDBWithCategories(t)

	ctx := context.Background()

	// Create multiple categories
	for i := 0; i < 5; i++ {
		cat := &model.Category{
			Name:     "Category" + string(rune('A'+i)),
			Slug:     "category" + string(rune('a'+i)),
			Level:    0,
			Path:     "/",
			IsActive: true,
		}
		repo.Create(ctx, cat)
	}

	// List with limit
	categories, err := repo.List(ctx, 3, 0)
	if err != nil {
		t.Fatalf("failed to list categories: %v", err)
	}

	if len(categories) != 3 {
		t.Errorf("expected 3 categories, got %d", len(categories))
	}
}

func TestCategoryRepository_GetChildren(t *testing.T) {
	db, repo := setupTestDBWithCategories(t)

	ctx := context.Background()

	// Create parent category
	parent := &model.Category{
		Name:     "Parent",
		Slug:     "parent",
		Level:    0,
		Path:     "/",
		IsActive: true,
	}
	repo.Create(ctx, parent)

	// Create child categories
	for i := 0; i < 3; i++ {
		cat := &model.Category{
			Name:     "Child" + string(rune('A'+i)),
			Slug:     "child" + string(rune('a'+i)),
			ParentID: &parent.ID,
			Level:    1,
			Path:     "/" + parent.Slug + "/",
			IsActive: true,
		}
		repo.Create(ctx, cat)
	}

	// Get children
	children, err := repo.GetChildren(ctx, parent.ID)
	if err != nil {
		t.Fatalf("failed to get children: %v", err)
	}

	if len(children) != 3 {
		t.Errorf("expected 3 children, got %d", len(children))
	}
}

func TestCategoryRepository_ExistsBySlug(t *testing.T) {
	db, repo := setupTestDBWithCategories(t)

	ctx := context.Background()

	// Create a category
	cat := &model.Category{
		Name:     "Test",
		Slug:     "test-slug",
		Level:    0,
		Path:     "/",
		IsActive: true,
	}
	repo.Create(ctx, cat)

	// Check if slug exists
	exists, err := repo.ExistsBySlug(ctx, "test-slug", nil)
	if err != nil {
		t.Fatalf("failed to check slug: %v", err)
	}

	if !exists {
		t.Error("expected slug to exist")
	}

	// Check if non-existent slug
	exists, err = repo.ExistsBySlug(ctx, "non-existent", nil)
	if err != nil {
		t.Fatalf("failed to check slug: %v", err)
	}

	if exists {
		t.Error("expected slug to not exist")
	}
}

func TestCategoryRepository_GetTree(t *testing.T) {
	db, repo := setupTestDBWithCategories(t)

	ctx := context.Background()

	// Create parent category
	parent := &model.Category{
		Name:     "Parent",
		Slug:     "parent",
		Level:    0,
		Path:     "/",
		IsActive: true,
	}
	repo.Create(ctx, parent)

	// Create child category
	child := &model.Category{
		Name:     "Child",
		Slug:     "child",
		ParentID: &parent.ID,
		Level:    1,
		Path:     "/" + parent.Slug + "/",
		IsActive: true,
	}
	repo.Create(ctx, child)

	// Get tree
	tree, err := repo.GetTree(ctx)
	if err != nil {
		t.Fatalf("failed to get tree: %v", err)
	}

	if len(tree) != 1 {
		t.Errorf("expected 1 root category, got %d", len(tree))
	}

	if len(tree[0].Children) != 1 {
		t.Errorf("expected 1 child, got %d", len(tree[0].Children))
	}
}

func TestCategoryRepository_Count(t *testing.T) {
	db, repo := setupTestDBWithCategories(t)

	ctx := context.Background()

	// Create categories
	for i := 0; i < 3; i++ {
		cat := &model.Category{
			Name:     "Category" + string(rune('A'+i)),
			Slug:     "category" + string(rune('a'+i)),
			Level:    0,
			Path:     "/",
			IsActive: true,
		}
		repo.Create(ctx, cat)
	}

	// Count
	count, err := repo.Count(ctx, nil)
	if err != nil {
		t.Fatalf("failed to count categories: %v", err)
	}

	if count != 3 {
		t.Errorf("expected 3 categories, got %d", count)
	}
}

func TestCategoryRepository_GetActiveCategories(t *testing.T) {
	db, repo := setupTestDBWithCategories(t)

	ctx := context.Background()

	// Create active and inactive categories
	activeCat := &model.Category{
		Name:     "Active Category",
		Slug:     "active-category",
		Level:    0,
		Path:     "/",
		IsActive: true,
	}
	repo.Create(ctx, activeCat)

	inactiveCat := &model.Category{
		Name:     "Inactive Category",
		Slug:     "inactive-category",
		Level:    0,
		Path:     "/",
		IsActive: false,
	}
	repo.Create(ctx, inactiveCat)

	// Get active categories
	activeCategories, err := repo.GetActiveCategories(ctx)
	if err != nil {
		t.Fatalf("failed to get active categories: %v", err)
	}

	if len(activeCategories) != 1 {
		t.Errorf("expected 1 active category, got %d", len(activeCategories))
	}

	if activeCategories[0].Name != "Active Category" {
		t.Errorf("expected 'Active Category', got '%s'", activeCategories[0].Name)
	}
}

// BrandRepository tests

func setupTestDBWithBrands(t *testing.T) (*gorm.DB, *BrandRepository) {
	t.Helper()

	db := setupTestDB(t)
	repo := NewBrandRepository(db)
	return db, repo
}

func TestBrandRepository_Create(t *testing.T) {
	db, repo := setupTestDBWithBrands(t)

	ctx := context.Background()

	brand := &model.Brand{
		Name:     "Nike",
		Slug:     "nike",
		IsActive: true,
	}

	err := repo.Create(ctx, brand)
	if err != nil {
		t.Fatalf("failed to create brand: %v", err)
	}

	if brand.ID == "" {
		t.Error("expected brand ID to be generated")
	}

	var count int64
	db.Model(&model.Brand{}).Count(&count)
	if count != 1 {
		t.Errorf("expected 1 brand, got %d", count)
	}
}

func TestBrandRepository_GetByID(t *testing.T) {
	db, repo := setupTestDBWithBrands(t)

	ctx := context.Background()

	brand := &model.Brand{
		Name:     "Adidas",
		Slug:     "adidas",
		IsActive: true,
	}
	repo.Create(ctx, brand)

	result, err := repo.GetByID(ctx, brand.ID)
	if err != nil {
		t.Fatalf("failed to get brand: %v", err)
	}

	if result == nil {
		t.Fatal("expected brand to be found")
	}

	if result.Name != "Adidas" {
		t.Errorf("expected name 'Adidas', got '%s'", result.Name)
	}
}

func TestBrandRepository_Update(t *testing.T) {
	db, repo := setupTestDBWithBrands(t)

	ctx := context.Background()

	brand := &model.Brand{
		Name:     "Puma",
		Slug:     "puma",
		IsActive: true,
	}
	repo.Create(ctx, brand)

	brand.Name = "Puma Sport"
	err := repo.Update(ctx, brand)
	if err != nil {
		t.Fatalf("failed to update brand: %v", err)
	}

	result, err := repo.GetByID(ctx, brand.ID)
	if err != nil {
		t.Fatalf("failed to get brand: %v", err)
	}

	if result.Name != "Puma Sport" {
		t.Errorf("expected name 'Puma Sport', got '%s'", result.Name)
	}
}

func TestBrandRepository_SoftDelete(t *testing.T) {
	db, repo := setupTestDBWithBrands(t)

	ctx := context.Background()

	brand := &model.Brand{
		Name:     "Reebok",
		Slug:     "reebok",
		IsActive: true,
	}
	repo.Create(ctx, brand)

	err := repo.SoftDelete(ctx, brand.ID)
	if err != nil {
		t.Fatalf("failed to soft delete brand: %v", err)
	}

	result, err := repo.GetByID(ctx, brand.ID)
	if err != nil {
		t.Fatalf("failed to get brand: %v", err)
	}

	if result != nil {
		t.Error("expected brand to be deleted")
	}
}

func TestBrandRepository_List(t *testing.T) {
	db, repo := setupTestDBWithBrands(t)

	ctx := context.Background()

	// Create multiple brands
	for i := 0; i < 5; i++ {
		brand := &model.Brand{
			Name:     "Brand" + string(rune('A'+i)),
			Slug:     "brand" + string(rune('a'+i)),
			IsActive: true,
		}
		repo.Create(ctx, brand)
	}

	// List with limit
	brands, err := repo.List(ctx, 3, 0)
	if err != nil {
		t.Fatalf("failed to list brands: %v", err)
	}

	if len(brands) != 3 {
		t.Errorf("expected 3 brands, got %d", len(brands))
	}
}

func TestBrandRepository_SearchBrands(t *testing.T) {
	db, repo := setupTestDBWithBrands(t)

	ctx := context.Background()

	// Create brands
	for i := 0; i < 3; i++ {
		brand := &model.Brand{
			Name:     "Nike" + string(rune('A'+i)),
			Slug:     "nike" + string(rune('a'+i)),
			IsActive: true,
		}
		repo.Create(ctx, brand)
	}

	// Search
	brands, err := repo.SearchBrands(ctx, "nike", 10)
	if err != nil {
		t.Fatalf("failed to search brands: %v", err)
	}

	if len(brands) != 3 {
		t.Errorf("expected 3 brands, got %d", len(brands))
	}
}

func TestBrandRepository_ExistsBySlug(t *testing.T) {
	db, repo := setupTestDBWithBrands(t)

	ctx := context.Background()

	brand := &model.Brand{
		Name:     "Under Armour",
		Slug:     "under-armour",
		IsActive: true,
	}
	repo.Create(ctx, brand)

	exists, err := repo.ExistsBySlug(ctx, "under-armour", nil)
	if err != nil {
		t.Fatalf("failed to check slug: %v", err)
	}

	if !exists {
		t.Error("expected slug to exist")
	}
}

func TestBrandRepository_Count(t *testing.T) {
	db, repo := setupTestDBWithBrands(t)

	ctx := context.Background()

	// Create brands
	for i := 0; i < 3; i++ {
		brand := &model.Brand{
			Name:     "Brand" + string(rune('A'+i)),
			Slug:     "brand" + string(rune('a'+i)),
			IsActive: true,
		}
		repo.Create(ctx, brand)
	}

	count, err := repo.Count(ctx)
	if err != nil {
		t.Fatalf("failed to count brands: %v", err)
	}

	if count != 3 {
		t.Errorf("expected 3 brands, got %d", count)
	}
}

// ProductRepository tests

func setupTestDBWithProducts(t *testing.T) (*gorm.DB, *ProductRepository) {
	t.Helper()

	db := setupTestDB(t)
	repo := NewProductRepository(db)
	return db, repo
}

func TestProductRepository_Create(t *testing.T) {
	db, repo := setupTestDBWithProducts(t)

	ctx := context.Background()

	product := &model.Product{
		Name:     "iPhone 15",
		SKU:      "IPHONE-15",
		Status:   model.ProductStatusDraft,
		IsActive: true,
	}

	err := repo.Create(ctx, product)
	if err != nil {
		t.Fatalf("failed to create product: %v", err)
	}

	if product.ID == "" {
		t.Error("expected product ID to be generated")
	}

	var count int64
	db.Model(&model.Product{}).Count(&count)
	if count != 1 {
		t.Errorf("expected 1 product, got %d", count)
	}
}

func TestProductRepository_GetByID(t *testing.T) {
	db, repo := setupTestDBWithProducts(t)

	ctx := context.Background()

	product := &model.Product{
		Name:     "Samsung Galaxy",
		SKU:      "SAMSUNG-GALAXY",
		Status:   model.ProductStatusPublished,
		IsActive: true,
	}
	repo.Create(ctx, product)

	result, err := repo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("failed to get product: %v", err)
	}

	if result == nil {
		t.Fatal("expected product to be found")
	}

	if result.Name != "Samsung Galaxy" {
		t.Errorf("expected name 'Samsung Galaxy', got '%s'", result.Name)
	}
}

func TestProductRepository_GetBySKU(t *testing.T) {
	db, repo := setupTestDBWithProducts(t)

	ctx := context.Background()

	product := &model.Product{
		Name:     "Google Pixel",
		SKU:      "PIXEL-7",
		Status:   model.ProductStatusPublished,
		IsActive: true,
	}
	repo.Create(ctx, product)

	result, err := repo.GetBySKU(ctx, "PIXEL-7")
	if err != nil {
		t.Fatalf("failed to get product by SKU: %v", err)
	}

	if result == nil {
		t.Fatal("expected product to be found")
	}

	if result.Name != "Google Pixel" {
		t.Errorf("expected name 'Google Pixel', got '%s'", result.Name)
	}
}

func TestProductRepository_Update(t *testing.T) {
	db, repo := setupTestDBWithProducts(t)

	ctx := context.Background()

	product := &model.Product{
		Name:     "MacBook Pro",
		SKU:      "MBP-14",
		Status:   model.ProductStatusDraft,
		IsActive: true,
	}
	repo.Create(ctx, product)

	product.Name = "MacBook Pro 14"
	product.Status = model.ProductStatusPublished
	err := repo.Update(ctx, product)
	if err != nil {
		t.Fatalf("failed to update product: %v", err)
	}

	result, err := repo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("failed to get product: %v", err)
	}

	if result.Name != "MacBook Pro 14" {
		t.Errorf("expected name 'MacBook Pro 14', got '%s'", result.Name)
	}

	if result.Status != model.ProductStatusPublished {
		t.Errorf("expected status 'published', got '%s'", result.Status)
	}
}

func TestProductRepository_SoftDelete(t *testing.T) {
	db, repo := setupTestDBWithProducts(t)

	ctx := context.Background()

	product := &model.Product{
		Name:     "iPad Air",
		SKU:      "IPAD-AIR",
		Status:   model.ProductStatusPublished,
		IsActive: true,
	}
	repo.Create(ctx, product)

	err := repo.SoftDelete(ctx, product.ID)
	if err != nil {
		t.Fatalf("failed to soft delete product: %v", err)
	}

	result, err := repo.GetByID(ctx, product.ID)
	if err != nil {
		t.Fatalf("failed to get product: %v", err)
	}

	if result != nil {
		t.Error("expected product to be deleted")
	}
}

func TestProductRepository_List(t *testing.T) {
	db, repo := setupTestDBWithProducts(t)

	ctx := context.Background()

	// Create products
	for i := 0; i < 5; i++ {
		product := &model.Product{
			Name:     "Product" + string(rune('A'+i)),
			SKU:      "PROD-" + string(rune('A'+i)),
			Status:   model.ProductStatusPublished,
			IsActive: true,
		}
		repo.Create(ctx, product)
	}

	// List with limit
	products, err := repo.List(ctx, repository.ProductFilters{
		Limit: 3,
		Offset: 0,
	})
	if err != nil {
		t.Fatalf("failed to list products: %v", err)
	}

	if len(products) != 3 {
		t.Errorf("expected 3 products, got %d", len(products))
	}
}

func TestProductRepository_SearchProducts(t *testing.T) {
	db, repo := setupTestDBWithProducts(t)

	ctx := context.Background()

	// Create products with similar names
	for i := 0; i < 3; i++ {
		product := &model.Product{
			Name:     "iPhone" + string(rune('1'+i)),
			SKU:      "IPHONE-" + string(rune('1'+i)),
			Status:   model.ProductStatusPublished,
			IsActive: true,
		}
		repo.Create(ctx, product)
	}

	// Search
	products, err := repo.SearchProducts(ctx, "iphone", 10)
	if err != nil {
		t.Fatalf("failed to search products: %v", err)
	}

	if len(products) != 3 {
		t.Errorf("expected 3 products, got %d", len(products))
	}
}

func TestProductRepository_ExistsBySKU(t *testing.T) {
	db, repo := setupTestDBWithProducts(t)

	ctx := context.Background()

	product := &model.Product{
		Name:     "Test Product",
		SKU:      "TEST-SKU-123",
		Status:   model.ProductStatusDraft,
		IsActive: true,
	}
	repo.Create(ctx, product)

	exists, err := repo.ExistsBySKU(ctx, "TEST-SKU-123", nil)
	if err != nil {
		t.Fatalf("failed to check SKU: %v", err)
	}

	if !exists {
		t.Error("expected SKU to exist")
	}
}

func TestProductRepository_Count(t *testing.T) {
	db, repo := setupTestDBWithProducts(t)

	ctx := context.Background()

	// Create products
	for i := 0; i < 3; i++ {
		product := &model.Product{
			Name:     "Product" + string(rune('A'+i)),
			SKU:      "PROD-" + string(rune('A'+i)),
			Status:   model.ProductStatusPublished,
			IsActive: true,
		}
		repo.Create(ctx, product)
	}

	count, err := repo.Count(ctx, repository.ProductFilters{})
	if err != nil {
		t.Fatalf("failed to count products: %v", err)
	}

	if count != 3 {
		t.Errorf("expected 3 products, got %d", count)
	}
}

func TestProductRepository_GetPublishedCount(t *testing.T) {
	db, repo := setupTestDBWithProducts(t)

	ctx := context.Background()

	// Create published products
	for i := 0; i < 2; i++ {
		product := &model.Product{
			Name:     "Published" + string(rune('A'+i)),
			SKU:      "PUB-" + string(rune('A'+i)),
			Status:   model.ProductStatusPublished,
			IsActive: true,
		}
		repo.Create(ctx, product)
	}

	// Create draft product
	draftProduct := &model.Product{
		Name:     "Draft Product",
		SKU:      "DRAFT-1",
		Status:   model.ProductStatusDraft,
		IsActive: true,
	}
	repo.Create(ctx, draftProduct)

	count, err := repo.GetPublishedCount(ctx)
	if err != nil {
		t.Fatalf("failed to get published count: %v", err)
	}

	if count != 2 {
		t.Errorf("expected 2 published products, got %d", count)
	}
}

func TestProductRepository_GetProductsByCategory(t *testing.T) {
	db, repo := setupTestDBWithProducts(t)

	ctx := context.Background()

	// Create a category
	cat := &model.Category{
		Name:     "Electronics",
		Slug:     "electronics",
		Level:    0,
		Path:     "/",
		IsActive: true,
	}
	db.Create(&cat)

	// Create products in the category
	for i := 0; i < 3; i++ {
		product := &model.Product{
			Name:        "Product" + string(rune('A'+i)),
			SKU:         "PROD-" + string(rune('A'+i)),
			Status:      model.ProductStatusPublished,
			IsActive:    true,
			CategoryIDs: []string{cat.ID},
		}
		repo.Create(ctx, product)
	}

	// Get products by category
	products, err := repo.GetProductsByCategory(ctx, cat.ID)
	if err != nil {
		t.Fatalf("failed to get products by category: %v", err)
	}

	if len(products) != 3 {
		t.Errorf("expected 3 products, got %d", len(products))
	}
}
