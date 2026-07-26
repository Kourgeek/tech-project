package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"user-service/internal/model"
	"user-service/internal/wishlist/repository"
	"user-service/internal/redis_cache"

	"github.com/google/uuid"
)

type WishlistService struct {
	wishlistRepo *repository.WishlistRepository
	cache        *redis_cache.Cache
}

func NewWishlistService(wishlistRepo *repository.WishlistRepository, cache *redis_cache.Cache) *WishlistService {
	return &WishlistService{wishlistRepo: wishlistRepo, cache: cache}
}

func (s *WishlistService) AddToWishlist(ctx context.Context, userID, productID string) (*model.WishlistItem, error) {
	if userID == "" || productID == "" {
		return nil, errors.New("user ID and product ID are required")
	}
	if _, err := uuid.Parse(userID); err != nil {
		return nil, fmt.Errorf("invalid user ID format: %w", err)
	}

	exists, err := s.wishlistRepo.Exists(ctx, userID, productID)
	if err != nil {
		return nil, fmt.Errorf("failed to check wishlist: %w", err)
	}
	if exists {
		return nil, errors.New("item already in wishlist")
	}

	item := &model.WishlistItem{
		UserID:    uuid.MustParse(userID),
		ProductID: productID,
		AddedAt:   time.Now(),
	}

	if err := s.wishlistRepo.Create(ctx, item); err != nil {
		return nil, fmt.Errorf("failed to add to wishlist: %w", err)
	}

	_ = s.cache.DeleteUserWishlist(ctx, userID)

	return item, nil
}

func (s *WishlistService) GetUserWishlist(ctx context.Context, userID string) ([]model.WishlistItem, error) {
	if userID == "" {
		return nil, errors.New("user ID is required")
	}

	cached, err := s.cache.GetUserWishlist(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("cache get error: %w", err)
	}
	if cached != nil {
		var items []model.WishlistItem
		if err := s.cache.UnmarshalJSON(cached, &items); err == nil {
			return items, nil
		}
	}

	items, err := s.wishlistRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get wishlist: %w", err)
	}

	data, err := s.cache.MarshalJSON(items)
	if err == nil {
		_ = s.cache.SetUserWishlist(ctx, userID, data)
	}

	return items, nil
}

func (s *WishlistService) RemoveFromWishlist(ctx context.Context, userID, productID string) error {
	if userID == "" || productID == "" {
		return errors.New("user ID and product ID are required")
	}

	if err := s.wishlistRepo.Delete(ctx, userID, productID); err != nil {
		return fmt.Errorf("failed to remove from wishlist: %w", err)
	}

	_ = s.cache.DeleteUserWishlist(ctx, userID)

	return nil
}
