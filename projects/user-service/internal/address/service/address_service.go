package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"user-service/internal/model"
	"user-service/internal/address/repository"
	"user-service/internal/redis_cache"

	"github.com/google/uuid"
)

type AddressService struct {
	addressRepo *repository.AddressRepository
	cache       *redis_cache.Cache
}

func NewAddressService(addressRepo *repository.AddressRepository, cache *redis_cache.Cache) *AddressService {
	return &AddressService{addressRepo: addressRepo, cache: cache}
}

func (s *AddressService) AddAddress(ctx context.Context, userID string, input *model.Address) (*model.Address, error) {
	if userID == "" {
		return nil, errors.New("user ID is required")
	}
	if _, err := uuid.Parse(userID); err != nil {
		return nil, fmt.Errorf("invalid user ID format: %w", err)
	}

	addr := &model.Address{
		UserID:     uuid.MustParse(userID),
		Type:       input.Type,
		FullName:   input.FullName,
		Line1:      input.Line1,
		Line2:      input.Line2,
		City:       input.City,
		PostalCode: input.PostalCode,
		Country:    input.Country,
		IsDefault:  input.IsDefault,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if addr.Type == "" {
		addr.Type = "shipping"
	}
	if err := s.addressRepo.Create(ctx, addr); err != nil {
		return nil, fmt.Errorf("failed to create address: %w", err)
	}

	if addr.IsDefault {
		_ = s.addressRepo.SetNonDefault(ctx, userID, addr.ID)
	}

	_ = s.cache.DeleteUserAddresses(ctx, userID)

	return addr, nil
}

func (s *AddressService) UpdateAddress(ctx context.Context, userID, addressID string, input *model.Address) (*model.Address, error) {
	if userID == "" || addressID == "" {
		return nil, errors.New("user ID and address ID are required")
	}

	addr, err := s.addressRepo.GetByID(ctx, addressID)
	if err != nil {
		return nil, fmt.Errorf("failed to get address: %w", err)
	}
	if addr == nil || addr.UserID.String() != userID {
		return nil, errors.New("address not found")
	}

	if input.Type != "" {
		addr.Type = input.Type
	}
	if input.FullName != "" {
		addr.FullName = input.FullName
	}
	if input.Line1 != "" {
		addr.Line1 = input.Line1
	}
	if input.Line2 != "" {
		addr.Line2 = input.Line2
	}
	if input.City != "" {
		addr.City = input.City
	}
	if input.PostalCode != "" {
		addr.PostalCode = input.PostalCode
	}
	if input.Country != "" {
		addr.Country = input.Country
	}
	if input.IsDefault {
		_ = s.addressRepo.SetNonDefault(ctx, userID, addr.ID)
		addr.IsDefault = true
	}

	addr.UpdatedAt = time.Now()
	if err := s.addressRepo.Update(ctx, addr); err != nil {
		return nil, fmt.Errorf("failed to update address: %w", err)
	}

	_ = s.cache.DeleteUserAddresses(ctx, userID)

	return addr, nil
}

func (s *AddressService) DeleteAddress(ctx context.Context, userID, addressID string) error {
	if userID == "" || addressID == "" {
		return errors.New("user ID and address ID are required")
	}

	addr, err := s.addressRepo.GetByID(ctx, addressID)
	if err != nil {
		return fmt.Errorf("failed to get address: %w", err)
	}
	if addr == nil || addr.UserID.String() != userID {
		return errors.New("address not found")
	}

	if err := s.addressRepo.Delete(ctx, addressID); err != nil {
		return fmt.Errorf("failed to delete address: %w", err)
	}

	_ = s.cache.DeleteUserAddresses(ctx, userID)

	return nil
}

func (s *AddressService) GetUserAddresses(ctx context.Context, userID string) ([]model.Address, error) {
	if userID == "" {
		return nil, errors.New("user ID is required")
	}

	cached, err := s.cache.GetUserAddresses(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("cache get error: %w", err)
	}
	if cached != nil {
		var addresses []model.Address
		if err := s.cache.UnmarshalJSON(cached, &addresses); err == nil {
			return addresses, nil
		}
	}

	addresses, err := s.addressRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get addresses: %w", err)
	}

	data, err := s.cache.MarshalJSON(addresses)
	if err == nil {
		_ = s.cache.SetUserAddresses(ctx, userID, data)
	}

	return addresses, nil
}
