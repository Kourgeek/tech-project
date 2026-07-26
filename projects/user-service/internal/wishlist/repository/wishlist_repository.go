package repository

import (
	"context"
	"errors"
	"time"

	"user-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WishlistRepository struct {
	db *gorm.DB
}

func NewWishlistRepository(db *gorm.DB) *WishlistRepository {
	return &WishlistRepository{db: db}
}

func (r *WishlistRepository) Create(ctx context.Context, item *model.WishlistItem) error {
	item.ID = uuid.New()
	item.AddedAt = time.Now()
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *WishlistRepository) GetByUserID(ctx context.Context, userID string) ([]model.WishlistItem, error) {
	var items []model.WishlistItem
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("added_at DESC").
		Find(&items).Error
	return items, err
}

func (r *WishlistRepository) Delete(ctx context.Context, userID, productID string) error {
	result := r.db.WithContext(ctx).
		Where("user_id = ? AND product_id = ?", userID, productID).
		Delete(&model.WishlistItem{})
	if result.RowsAffected == 0 {
		return errors.New("wishlist item not found")
	}
	return result.Error
}

func (r *WishlistRepository) Exists(ctx context.Context, userID, productID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.WishlistItem{}).
		Where("user_id = ? AND product_id = ?", userID, productID).
		Count(&count).Error
	return count > 0, err
}
