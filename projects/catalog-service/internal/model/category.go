package model

import (
	"time"
)

// Category represents a category in the catalog.
type Category struct {
	ID        string     `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name      string     `json:"name" gorm:"size:255;not null"`
	Slug      string     `json:"slug" gorm:"size:255;uniqueIndex;not null"`
	ParentID  *string    `json:"parent_id,omitempty" gorm:"type:uuid"`
	Level     int        `json:"level" gorm:"not null;default:0"`
	Path      string     `json:"path" gorm:"not null;default:'/'"`
	IsActive  bool       `json:"is_active" gorm:"not null;default:true"`
	CreatedAt time.Time  `json:"created_at" gorm:"not null;default:now()"`
	UpdatedAt time.Time  `json:"updated_at" gorm:"not null;default:now()"`
	DeletedAt *time.Time `json:"-" gorm:"index"`
}

// TableName overrides the table name for Category model.
func (Category) TableName() string {
	return "categories"
}

// CategoryTree represents a category with its children for tree structures.
type CategoryTree struct {
	ID        string          `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name      string          `json:"name" gorm:"size:255;not null"`
	Slug      string          `json:"slug" gorm:"size:255;uniqueIndex;not null"`
	Level     int             `json:"level" gorm:"not null;default:0"`
	Path      string          `json:"path" gorm:"not null;default:'/'"`
	Children  []CategoryTree  `json:"children,omitempty" gorm:"-"`
}

// Product represents a product in the catalog.
type Product struct {
	ID          string      `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	SellerID    string      `json:"seller_id" gorm:"type:uuid;not null;index"`
	Name        string      `json:"name" gorm:"size:500;not null"`
	Description string      `json:"description" gorm:"size:65535;not null;default:''"`
	SKU         string      `json:"sku" gorm:"size:100;uniqueIndex;not null"`
	BasePrice   float64     `json:"base_price" gorm:"type:decimal(15,2);not null"`
	Currency    string      `json:"currency" gorm:"size:3;not null;default:'USD'"`
	Attributes  JSONMap     `json:"attributes" gorm:"type:jsonb;not null;default:'{}'"`
	Images      JSONArray   `json:"images" gorm:"type:jsonb;not null;default:'[]'"`
	Status      string      `json:"status" gorm:"size:20;not null;default:'draft';index"`
	CreatedAt   time.Time   `json:"created_at" gorm:"not null;default:now()"`
	UpdatedAt   time.Time   `json:"updated_at" gorm:"not null;default:now()"`
	DeletedAt   *time.Time  `json:"-" gorm:"index"`

	// Eager-loaded relations
	Categories []Category `json:"categories,omitempty" gorm:"many2many:product_categories;"`
	Tags       []Tag      `json:"tags,omitempty" gorm:"many2many:product_tags;"`
}

// TableName overrides the table name for Product model.
func (Product) TableName() string {
	return "products"
}

// Tag represents a tag in the catalog.
type Tag struct {
	ID        string    `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name      string    `json:"name" gorm:"size:100;uniqueIndex;not null"`
	Slug      string    `json:"slug" gorm:"size:100;uniqueIndex;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"not null;default:now()"`
}

// TableName overrides the table name for Tag model.
func (Tag) TableName() string {
	return "tags"
}

// JSONMap is a helper type for JSONB columns.
type JSONMap map[string]interface{}

// JSONArray is a helper type for JSONB array columns.
type JSONArray []interface{}

// Pagination represents pagination metadata.
type Pagination struct {
	Page      int `json:"page"`
	PerPage   int `json:"per_page"`
	Total     int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// PaginatedResult represents a paginated response.
type PaginatedResult struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

// ErrorResponse represents an error response.
type ErrorResponse struct {
	Error string `json:"error"`
}

// HealthResponse represents a health check response.
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}
