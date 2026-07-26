package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Category represents a category in the catalog hierarchy.
type Category struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name      string         `json:"name" gorm:"size:255;not null"`
	Slug      string         `json:"slug" gorm:"size:255;uniqueIndex:not null"`
	ParentID  *uuid.UUID     `json:"parent_id,omitempty" gorm:"type:uuid"`
	Level     int            `json:"level" gorm:"not null;default:0"`
	Path      string         `json:"path" gorm:"size:2048;not null;default:'/'"`
	IsActive  bool           `json:"is_active" gorm:"not null;default:true"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt *time.Time     `json:"-" gorm:"index"`
	Children  []Category     `json:"children,omitempty" gorm:"-"`
	Products  []Product      `json:"products,omitempty" gorm:"-"`
}

// CategoryTree is used for tree-structured responses.
type CategoryTree struct {
	ID       uuid.UUID      `json:"id"`
	Name     string         `json:"name"`
	Slug     string         `json:"slug"`
	Level    int            `json:"level"`
	Path     string         `json:"path"`
	Children []CategoryTree `json:"children,omitempty"`
}

// Product represents a product in the catalog.
type Product struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	SellerID    uuid.UUID      `json:"seller_id" gorm:"type:uuid;not null;index"`
	Name        string         `json:"name" gorm:"size:500;not null"`
	Description string         `json:"description" gorm:"size:2048;not null;default:''"`
	SKU         string         `json:"sku" gorm:"size:100;uniqueIndex:not null"`
	BasePrice   float64        `json:"base_price" gorm:"type:decimal(15,2);not null"`
	Currency    string         `json:"currency" gorm:"size:3;not null;default:USD"`
	Attributes  JSONMap        `json:"attributes" gorm:"type:jsonb;not null;default:'{}'"`
	Images      JSONArray      `json:"images" gorm:"type:jsonb;not null;default:'[]'"`
	Status      string         `json:"status" gorm:"size:20;not null;default:draft"`
	Categories  []Category     `json:"categories,omitempty" gorm:"many2many:product_categories;"`
	Tags        []Tag          `json:"tags,omitempty" gorm:"many2many:product_tags;"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"-" gorm:"index"`
}

// Tag represents a product tag.
type Tag struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name      string    `json:"name" gorm:"size:100;uniqueIndex:not null"`
	Slug      string    `json:"slug" gorm:"size:100;uniqueIndex:not null"`
	CreatedAt time.Time `json:"created_at"`
}

// ProductCategory is the join table for product-categories.
type ProductCategory struct {
	ProductID  uuid.UUID `gorm:"primaryKey"`
	CategoryID uuid.UUID `gorm:"primaryKey"`
}

// ProductTag is the join table for product-tags.
type ProductTag struct {
	ProductID uuid.UUID `gorm:"primaryKey"`
	TagID     uuid.UUID `gorm:"primaryKey"`
}

// JSONMap is a custom type for JSONB column.
type JSONMap map[string]interface{}

// JSONArray is a custom type for JSON array column.
type JSONArray []string

func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	bytes, err := json.Marshal(j)
	if err != nil {
		return nil, fmt.Errorf("JSONMap Value error: %w", err)
	}
	return string(bytes), nil
}

func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = make(map[string]interface{})
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("JSONMap Scan: invalid value type")
	}
	if len(bytes) == 0 {
		*j = make(map[string]interface{})
		return nil
	}
	return json.Unmarshal(bytes, j)
}

func (j JSONArray) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	bytes, err := json.Marshal(j)
	if err != nil {
		return nil, fmt.Errorf("JSONArray Value error: %w", err)
	}
	return string(bytes), nil
}

func (j *JSONArray) Scan(value interface{}) error {
	if value == nil {
		*j = make([]string, 0)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("JSONArray Scan: invalid value type")
	}
	if len(bytes) == 0 {
		*j = make([]string, 0)
		return nil
	}
	return json.Unmarshal(bytes, j)
}
