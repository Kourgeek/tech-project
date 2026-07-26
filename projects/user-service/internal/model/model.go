package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email     string    `json:"email" gorm:"size:255;uniqueIndex:not null"`
	Phone     string    `json:"phone" gorm:"size:50"`
	FirstName string    `json:"first_name" gorm:"size:255"`
	LastName  string    `json:"last_name" gorm:"size:255"`
	AvatarURL string    `json:"avatar_url" gorm:"size:1024"`
	Role      string    `json:"role" gorm:"size:50;not null;default:customer"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Address struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;not null;index"`
	Type      string    `json:"type" gorm:"size:50;not null;default:shipping"`
	FullName  string    `json:"full_name" gorm:"size:255;not null"`
	Line1     string    `json:"line1" gorm:"size:512;not null"`
	Line2     string    `json:"line2" gorm:"size:512"`
	City      string    `json:"city" gorm:"size:255;not null"`
	PostalCode string   `json:"postal_code" gorm:"size:20;not null"`
	Country   string    `json:"country" gorm:"size:100;not null"`
	IsDefault bool      `json:"is_default" gorm:"not null;default:false"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WishlistItem struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;not null;index:idx_wishlist_user_product,unique"`
	ProductID string    `json:"product_id" gorm:"size:255;not null;index:idx_wishlist_user_product,unique"`
	AddedAt   time.Time `json:"added_at"`
}

type JSONMap map[string]interface{}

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
