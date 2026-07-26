package repository

import (
	"context"
	"testing"

	"catalog-service/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func getTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=catalog_db test_db sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)

	t.Cleanup(func() {
		sqlDB.Close()
	})

	return db
}

func TestCategoryRepository_Create(t *testing.T) {
	db := getTestDB(t)
	repo := NewCategoryRepository(db)
	ctx := context.Background()

	cat := &model.Category{
		Name:   "Electronics",
		Slug:   "electronics",
		Level:  0,
		Path:   "/electronics/",
		IsActive: true,
	}

	err := repo.Create(ctx, cat)
	require.NoError(t, err)
	assert.NotEmpty(t, cat.ID)

	created, err := repo.GetByID(ctx, cat.ID)
	require.NoError(t, err)
	assert.NotNil(t, created)
	assert.Equal(t, "Electronics", created.Name)
}

func TestCategoryRepository_GetByID(t *testing.T) {
	db := getTestDB(t)
	repo := NewCategoryRepository(db)
	ctx := context.Background()

	cat := &model.Category{
		Name:   "Audio",
		Slug:   "audio",
		Level:  1,
		Path:   "/electronics/audio/",
		IsActive: true,
	}
	err := repo.Create(ctx, cat)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, cat.ID)
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, cat.Name, found.Name)
	assert.Equal(t, cat.Slug, found.Slug)
}

func TestCategoryRepository_GetByID_NotFound(t *testing.T) {
	db := getTestDB(t)
	repo := NewCategoryRepository(db)
	ctx := context.Background()

	nonExistentID := uuid.New()
	found, err := repo.GetByID(ctx, nonExistentID)
	require.NoError(t, err)
	assert.Nil(t, found)
}

func TestCategoryRepository_GetBySlug(t *testing.T) {
	db := getTestDB(t)
	repo := NewCategoryRepository(db)
	ctx := context.Background()

	cat := &model.Category{
		Name:   "Smartphones",
		Slug:   "smartphones",
		Level:  2,
		Path:   "/electronics/phones/smartphones/",
		IsActive: true,
	}
	err := repo.Create(ctx, cat)
	require.NoError(t, err)

	found, err := repo.GetBySlug(ctx, "smartphones")
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, cat.Name, found.Name)
}

func TestCategoryRepository_Update(t *testing.T) {
	db := getTestDB(t)
	repo := NewCategoryRepository(db)
	ctx := context.Background()

	cat := &model.Category{
		Name:   "Updated Name",
		Slug:   "updated-name",
		Level:  0,
		Path:   "/updated-name/",
		IsActive: true,
	}
	err := repo.Create(ctx, cat)
	require.NoError(t, err)

	cat.Name = "Completely New Name"
	cat.IsActive = false
	err = repo.Update(ctx, cat)
	require.NoError(t, err)

	updated, err := repo.GetByID(ctx, cat.ID)
	require.NoError(t, err)
	assert.NotNil(t, updated)
	assert.Equal(t, "Completely New Name", updated.Name)
	assert.False(t, updated.IsActive)
}

func TestCategoryRepository_ExistsBySlug(t *testing.T) {
	db := getTestDB(t)
	repo := NewCategoryRepository(db)
	ctx := context.Background()

	cat := &model.Category{
		Name:   "Test",
		Slug:   "test-slug",
		Level:  0,
		Path:   "/test-slug/",
		IsActive: true,
	}
	err := repo.Create(ctx, cat)
	require.NoError(t, err)

	exists, err := repo.ExistsBySlug(ctx, "test-slug", nil)
	require.NoError(t, err)
	assert.True(t, exists)

	notExists, err := repo.ExistsBySlug(ctx, "non-existent", nil)
	require.NoError(t, err)
	assert.False(t, notExists)
}

func TestCategoryRepository_ExistsBySlug_ExcludeID(t *testing.T) {
	db := getTestDB(t)
	repo := NewCategoryRepository(db)
	ctx := context.Background()

	cat := &model.Category{
		Name:   "Test",
		Slug:   "test-slug-exclude",
		Level:  0,
		Path:   "/test-slug-exclude/",
		IsActive: true,
	}
	err := repo.Create(ctx, cat)
	require.NoError(t, err)

	exists, err := repo.ExistsBySlug(ctx, "test-slug-exclude", &cat.ID)
	require.NoError(t, err)
	assert.False(t, exists)

	otherID := uuid.New()
	exists, err = repo.ExistsBySlug(ctx, "test-slug-exclude", &otherID)
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestCategoryRepository_Count(t *testing.T) {
	db := getTestDB(t)
	repo := NewCategoryRepository(db)
	ctx := context.Background()

	cat := &model.Category{
		Name:   "Root Cat",
		Slug:   "root-cat",
		Level:  0,
		Path:   "/root-cat/",
		IsActive: true,
	}
	err := repo.Create(ctx, cat)
	require.NoError(t, err)

	count, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(1))
}

func TestCategoryRepository_List(t *testing.T) {
	db := getTestDB(t)
	repo := NewCategoryRepository(db)
	ctx := context.Background()

	parent := &model.Category{
		Name:   "Parent Category",
		Slug:   "parent-cat",
		Level:  0,
		Path:   "/parent-cat/",
		IsActive: true,
	}
	err := repo.Create(ctx, parent)
	require.NoError(t, err)

	child := &model.Category{
		Name:     "Child Category",
		Slug:     "child-cat",
		ParentID: &parent.ID,
		Level:    1,
		Path:     "/parent-cat/child-cat/",
		IsActive: true,
	}
	err = repo.Create(ctx, child)
	require.NoError(t, err)

	roots, err := repo.List(ctx, nil, 10, 0)
	require.NoError(t, err)
	assert.NotEmpty(t, roots)

	children, err := repo.List(ctx, &parent.ID, 10, 0)
	require.NoError(t, err)
	assert.NotEmpty(t, children)
	assert.Equal(t, child.Name, children[0].Name)
}

func TestCategoryRepository_GetTree(t *testing.T) {
	db := getTestDB(t)
	repo := NewCategoryRepository(db)
	ctx := context.Background()

	parent := &model.Category{
		Name:   "Electronics",
		Slug:   "electronics",
		Level:  0,
		Path:   "/electronics/",
		IsActive: true,
	}
	err := repo.Create(ctx, parent)
	require.NoError(t, err)

	child := &model.Category{
		Name:     "Audio",
		Slug:     "audio",
		ParentID: &parent.ID,
		Level:    1,
		Path:     "/electronics/audio/",
		IsActive: true,
	}
	err = repo.Create(ctx, child)
	require.NoError(t, err)

	tree, err := repo.GetTree(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, tree)

	var foundRoot *model.CategoryTree
	for i := range tree {
		if tree[i].ID == parent.ID {
			foundRoot = &tree[i]
			break
		}
	}
	assert.NotNil(t, foundRoot)
	assert.NotEmpty(t, foundRoot.Children)
}

func TestProductRepository_Create(t *testing.T) {
	db := getTestDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	sellerID := uuid.New()
	product := &model.Product{
		SellerID:    sellerID,
		Name:        "Wireless Headphones",
		Description: "Premium noise-cancelling headphones",
		SKU:         "WBH-001",
		BasePrice:   99.99,
		Currency:    "USD",
		Status:      "draft",
		Attributes:  model.JSONMap{"color": "black", "size": "one-size"},
		Images:      model.JSONArray{"https://example.com/img1.jpg"},
	}

	err := repo.Create(ctx, product)
	require.NoError(t, err)
	assert.NotEmpty(t, product.ID)

	found, err := repo.GetByID(ctx, product.ID)
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, product.SKU, found.SKU)
	assert.Equal(t, product.Name, found.Name)
}

func TestProductRepository_GetByID(t *testing.T) {
	db := getTestDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	sellerID := uuid.New()
	product := &model.Product{
		SellerID:    sellerID,
		Name:        "Test Product",
		Description: "Test description",
		SKU:         "TEST-001",
		BasePrice:   49.99,
		Currency:    "USD",
		Status:      "published",
	}
	err := repo.Create(ctx, product)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, product.ID)
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, product.Name, found.Name)
	assert.Equal(t, product.BasePrice, found.BasePrice)
}

func TestProductRepository_GetBySKU(t *testing.T) {
	db := getTestDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	sellerID := uuid.New()
	product := &model.Product{
		SellerID:    sellerID,
		Name:        "SKU Test Product",
		Description: "Testing SKU lookup",
		SKU:         "SKU-TEST-001",
		BasePrice:   29.99,
		Currency:    "USD",
		Status:      "draft",
	}
	err := repo.Create(ctx, product)
	require.NoError(t, err)

	found, err := repo.GetBySKU(ctx, "SKU-TEST-001")
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, product.ID, found.ID)
}

func TestProductRepository_GetByID_NotFound(t *testing.T) {
	db := getTestDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	nonExistentID := uuid.New()
	found, err := repo.GetByID(ctx, nonExistentID)
	require.NoError(t, err)
	assert.Nil(t, found)
}

func TestProductRepository_Update(t *testing.T) {
	db := getTestDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	sellerID := uuid.New()
	product := &model.Product{
		SellerID:    sellerID,
		Name:        "Original Name",
		Description: "Original description",
		SKU:         "UPD-001",
		BasePrice:   19.99,
		Currency:    "USD",
		Status:      "draft",
	}
	err := repo.Create(ctx, product)
	require.NoError(t, err)

	product.Name = "Updated Name"
	product.BasePrice = 29.99
	product.Status = "published"

	err = repo.Update(ctx, product)
	require.NoError(t, err)

	updated, err := repo.GetByID(ctx, product.ID)
	require.NoError(t, err)
	assert.NotNil(t, updated)
	assert.Equal(t, "Updated Name", updated.Name)
	assert.Equal(t, 29.99, updated.BasePrice)
	assert.Equal(t, "published", updated.Status)
}

func TestProductRepository_SoftDelete(t *testing.T) {
	db := getTestDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	sellerID := uuid.New()
	product := &model.Product{
		SellerID:    sellerID,
		Name:        "Delete Test",
		Description: "Will be deleted",
		SKU:         "DEL-001",
		BasePrice:   9.99,
		Currency:    "USD",
		Status:      "draft",
	}
	err := repo.Create(ctx, product)
	require.NoError(t, err)

	err = repo.SoftDelete(ctx, product.ID)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, product.ID)
	require.NoError(t, err)
	assert.Nil(t, found)
}

func TestProductRepository_List(t *testing.T) {
	db := getTestDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	sellerID := uuid.New()
	for i := 0; i < 5; i++ {
		product := &model.Product{
			SellerID:    sellerID,
			Name:        "List Test Product",
			Description: "For listing",
			SKU:         "LIST-00" + string(rune('1'+i)),
			BasePrice:   float64(10 + i),
			Currency:    "USD",
			Status:      "draft",
		}
		err := repo.Create(ctx, product)
		require.NoError(t, err)
	}

	filters := repository.ProductFilters{
		Limit:  3,
		Offset: 0,
	}

	products, err := repo.List(ctx, filters)
	require.NoError(t, err)
	assert.Len(t, products, 3)
}

func TestProductRepository_Count(t *testing.T) {
	db := getTestDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	sellerID := uuid.New()
	for i := 0; i < 3; i++ {
		product := &model.Product{
			SellerID:    sellerID,
			Name:        "Count Test",
			Description: "Count me",
			SKU:         "COUNT-00" + string(rune('1'+i)),
			BasePrice:   5.0,
			Currency:    "USD",
			Status:      "draft",
		}
		err := repo.Create(ctx, product)
		require.NoError(t, err)
	}

	filters := repository.ProductFilters{}
	count, err := repo.Count(ctx, filters)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(3))
}

func TestProductRepository_ExistsBySKU(t *testing.T) {
	db := getTestDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	sellerID := uuid.New()
	product := &model.Product{
		SellerID:    sellerID,
		Name:        "SKU Exists Test",
		Description: "Test",
		SKU:         "EXISTS-SKU-001",
		BasePrice:   1.0,
		Currency:    "USD",
		Status:      "draft",
	}
	err := repo.Create(ctx, product)
	require.NoError(t, err)

	exists, err := repo.ExistsBySKU(ctx, "EXISTS-SKU-001", nil)
	require.NoError(t, err)
	assert.True(t, exists)

	notExists, err := repo.ExistsBySKU(ctx, "NON-EXISTENT-SKU", nil)
	require.NoError(t, err)
	assert.False(t, notExists)
}

func TestProductRepository_GetPublishedCount(t *testing.T) {
	db := getTestDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	sellerID := uuid.New()
	product := &model.Product{
		SellerID:    sellerID,
		Name:        "Published Test",
		Description: "Test",
		SKU:         "PUB-001",
		BasePrice:   1.0,
		Currency:    "USD",
		Status:      "published",
	}
	err := repo.Create(ctx, product)
	require.NoError(t, err)

	count, err := repo.GetPublishedCount(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(1))
}

func TestTagRepository_Create(t *testing.T) {
	db := getTestDB(t)
	repo := NewTagRepository(db)
	ctx := context.Background()

	tag := &model.Tag{
		Name: "wireless",
		Slug: "wireless",
	}

	err := repo.Create(ctx, tag)
	require.NoError(t, err)
	assert.NotEmpty(t, tag.ID)

	found, err := repo.GetByID(ctx, tag.ID)
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, "wireless", found.Name)
}

func TestTagRepository_GetByID(t *testing.T) {
	db := getTestDB(t)
	repo := NewTagRepository(db)
	ctx := context.Background()

	tag := &model.Tag{
		Name: "bluetooth",
		Slug: "bluetooth",
	}
	err := repo.Create(ctx, tag)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, tag.ID)
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, "bluetooth", found.Name)
}

func TestTagRepository_GetBySlug(t *testing.T) {
	db := getTestDB(t)
	repo := NewTagRepository(db)
	ctx := context.Background()

	tag := &model.Tag{
		Name: "noise-cancelling",
		Slug: "noise-cancelling",
	}
	err := repo.Create(ctx, tag)
	require.NoError(t, err)

	found, err := repo.GetBySlug(ctx, "noise-cancelling")
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, "noise-cancelling", found.Slug)
}

func TestTagRepository_Update(t *testing.T) {
	db := getTestDB(t)
	repo := NewTagRepository(db)
	ctx := context.Background()

	tag := &model.Tag{
		Name: "old-name",
		Slug: "old-name",
	}
	err := repo.Create(ctx, tag)
	require.NoError(t, err)

	tag.Name = "new-name"
	tag.Slug = "new-name"

	err = repo.Update(ctx, tag)
	require.NoError(t, err)

	updated, err := repo.GetByID(ctx, tag.ID)
	require.NoError(t, err)
	assert.NotNil(t, updated)
	assert.Equal(t, "new-name", updated.Name)
	assert.Equal(t, "new-name", updated.Slug)
}

func TestTagRepository_Delete(t *testing.T) {
	db := getTestDB(t)
	repo := NewTagRepository(db)
	ctx := context.Background()

	tag := &model.Tag{
		Name: "delete-me",
		Slug: "delete-me",
	}
	err := repo.Create(ctx, tag)
	require.NoError(t, err)

	err = repo.Delete(ctx, tag.ID)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, tag.ID)
	require.NoError(t, err)
	assert.Nil(t, found)
}

func TestTagRepository_List(t *testing.T) {
	db := getTestDB(t)
	repo := NewTagRepository(db)
	ctx := context.Background()

	for _, name := range []string{"tag-a", "tag-b", "tag-c"} {
		tag := &model.Tag{
			Name: name,
			Slug: name,
		}
		err := repo.Create(ctx, tag)
		require.NoError(t, err)
	}

	tags, err := repo.List(ctx, 10, 0)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(tags), 3)
}

func TestTagRepository_Search(t *testing.T) {
	db := getTestDB(t)
	repo := NewTagRepository(db)
	ctx := context.Background()

	tag := &model.Tag{
		Name: "wireless-bluetooth-headphones",
		Slug: "wireless-bluetooth-headphones",
	}
	err := repo.Create(ctx, tag)
	require.NoError(t, err)

	results, err := repo.Search(ctx, "wireless", 10)
	require.NoError(t, err)
	assert.NotEmpty(t, results)
}
