package service

import (
	"context"
	"errors"
	"fmt"

	"user-service/internal/model"
	"user-service/internal/user/repository"
	"user-service/internal/redis_cache"

	"github.com/google/uuid"
)

type UserService struct {
	userRepo *repository.UserRepository
	cache    *redis_cache.Cache
}

func NewUserService(userRepo *repository.UserRepository, cache *redis_cache.Cache) *UserService {
	return &UserService{userRepo: userRepo, cache: cache}
}

func (s *UserService) GetUser(ctx context.Context, userID string) (*model.User, error) {
	if userID == "" {
		return nil, errors.New("user ID is required")
	}
	if _, err := uuid.Parse(userID); err != nil {
		return nil, fmt.Errorf("invalid user ID format: %w", err)
	}

	cached, err := s.cache.GetUserProfile(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("cache get error: %w", err)
	}
	if cached != nil {
		var user model.User
		if err := s.cache.UnmarshalJSON(cached, &user); err == nil {
			return &user, nil
		}
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	data, err := s.cache.MarshalJSON(user)
	if err == nil {
		_ = s.cache.SetUserProfile(ctx, userID, data)
	}

	return user, nil
}

func (s *UserService) UpdateUser(ctx context.Context, userID string, input *model.User) (*model.User, error) {
	if userID == "" {
		return nil, errors.New("user ID is required")
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	if input.Email != "" {
		user.Email = input.Email
	}
	if input.Phone != "" {
		user.Phone = input.Phone
	}
	if input.FirstName != "" {
		user.FirstName = input.FirstName
	}
	if input.LastName != "" {
		user.LastName = input.LastName
	}
	if input.AvatarURL != "" {
		user.AvatarURL = input.AvatarURL
	}
	if input.Role != "" {
		user.Role = input.Role
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	_ = s.cache.DeleteUserProfile(ctx, userID)

	return user, nil
}
