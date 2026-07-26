package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// User represents a user in the system.
type User struct {
	ID              uuid.UUID      `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email           string         `json:"email" gorm:"size:255;uniqueIndex:not null"`
	Password        string         `json:"-" gorm:"size:255;not null"`
	FirstName       string         `json:"first_name" gorm:"size:255"`
	LastName        string         `json:"last_name" gorm:"size:255"`
	IsActive        bool           `json:"is_active" gorm:"not null;default:true"`
	IsEmailVerified bool           `json:"is_email_verified" gorm:"not null;default:false"`
	LastLoginAt      *time.Time     `json:"last_login_at,omitempty" gorm:"type:timestamp"`
	FailedLoginCount int            `json:"-" gorm:"not null;default:0"`
	FailedLoginAt    *time.Time     `json:"-" gorm:"type:timestamp"`
	PasswordReset    PasswordReset  `json:"-" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       *time.Time     `json:"-" gorm:"index"`
}

// PasswordReset holds password reset tokens.
type PasswordReset struct {
	UserID      uuid.UUID  `gorm:"type:uuid;primaryKey"`
	Token       string     `gorm:"size:255;not null;uniqueIndex"`
	ExpiresAt   time.Time  `gorm:"type:timestamp;not null"`
	UsedAt      *time.Time `gorm:"type:timestamp"`
	CreatedAt   time.Time  `gorm:"type:timestamp;not null"`
	UpdatedAt   time.Time  `gorm:"type:timestamp;not null"`
	User        User       `gorm:"foreignKey:UserID"`
}

// RefreshToken holds refresh tokens in Redis.
type RefreshToken struct {
	UserID    uuid.UUID
	Token     string
	ExpiresAt time.Time
}

// TokenClaims holds JWT claims.
type TokenClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Type   string `json:"type"`
	jwt.RegisteredClaims
}

// JSONMap is a custom type for JSONB column.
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
