package repository

import (
	"context"
	"fmt"

	"auth-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserRepository handles user data persistence.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new user repository.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user in the database.
func (r *UserRepository) Create(ctx context.Context, user *model.User) error {
	result := r.db.WithContext(ctx).Create(user)
	if result.Error != nil {
		return fmt.Errorf("failed to create user: %w", result.Error)
	}
	return nil
}

// FindByEmail finds a user by email.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	result := r.db.WithContext(ctx).Where("email = ? AND deleted_at IS NULL", email).First(&user)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find user by email: %w", result.Error)
	}
	return &user, nil
}

// FindByID finds a user by ID.
func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	result := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&user)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find user by ID: %w", result.Error)
	}
	return &user, nil
}

// Update updates a user's information.
func (r *UserRepository) Update(ctx context.Context, user *model.User) error {
	result := r.db.WithContext(ctx).Save(user)
	if result.Error != nil {
		return fmt.Errorf("failed to update user: %w", result.Error)
	}
	return nil
}

// UpdateLastLogin updates the user's last login timestamp.
func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	now := gorm.NowFunc()
	result := r.db.WithContext(ctx).Model(&model.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"last_login_at": now,
			"failed_login_at": nil,
		})
	if result.Error != nil {
		return fmt.Errorf("failed to update last login: %w", result.Error)
	}
	return nil
}

// IncrementFailedLogin increments the failed login counter.
func (r *UserRepository) IncrementFailedLogin(ctx context.Context, userID uuid.UUID) error {
	result := r.db.WithContext(ctx).Model(&model.User{}).
		Where("id = ?", userID).
		Update("failed_login_count", gorm.Expr("failed_login_count + 1"))
	if result.Error != nil {
		return fmt.Errorf("failed to increment failed login: %w", result.Error)
	}
	return nil
}

// CreatePasswordReset creates a password reset record.
func (r *UserRepository) CreatePasswordReset(ctx context.Context, reset *model.PasswordReset) error {
	result := r.db.WithContext(ctx).Create(reset)
	if result.Error != nil {
		return fmt.Errorf("failed to create password reset: %w", result.Error)
	}
	return nil
}

// GetPasswordReset retrieves a password reset record by token.
func (r *UserRepository) GetPasswordReset(ctx context.Context, token string) (*model.PasswordReset, error) {
	var reset model.PasswordReset
	result := r.db.WithContext(ctx).Where("token = ? AND used_at IS NULL AND expires_at > ?", token, gorm.NowFunc()).First(&reset)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get password reset: %w", result.Error)
	}
	return &reset, nil
}

// MarkPasswordResetUsed marks a password reset token as used.
func (r *UserRepository) MarkPasswordResetUsed(ctx context.Context, token string) error {
	now := gorm.NowFunc()
	result := r.db.WithContext(ctx).Model(&model.PasswordReset{}).
		Where("token = ?", token).
		Update("used_at", now)
	if result.Error != nil {
		return fmt.Errorf("failed to mark password reset as used: %w", result.Error)
	}
	return nil
}

// ResetPassword updates the user's password.
func (r *UserRepository) ResetPassword(ctx context.Context, userID uuid.UUID, hashedPassword string) error {
	result := r.db.WithContext(ctx).Model(&model.User{}).
		Where("id = ?", userID).
		Update("password", hashedPassword)
	if result.Error != nil {
		return fmt.Errorf("failed to reset password: %w", result.Error)
	}
	return nil
}
