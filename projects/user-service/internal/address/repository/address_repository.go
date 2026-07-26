package repository

import (
	"context"
	"errors"
	"time"

	"user-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AddressRepository struct {
	db *gorm.DB
}

func NewAddressRepository(db *gorm.DB) *AddressRepository {
	return &AddressRepository{db: db}
}

func (r *AddressRepository) Create(ctx context.Context, addr *model.Address) error {
	addr.ID = uuid.New()
	addr.CreatedAt = time.Now()
	addr.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Create(addr).Error
}

func (r *AddressRepository) GetByID(ctx context.Context, id string) (*model.Address, error) {
	var addr model.Address
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&addr).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &addr, err
}

func (r *AddressRepository) Update(ctx context.Context, addr *model.Address) error {
	addr.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(addr).Error
}

func (r *AddressRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Address{}).Error
}

func (r *AddressRepository) GetByUserID(ctx context.Context, userID string) ([]model.Address, error) {
	var addresses []model.Address
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("is_default DESC, created_at DESC").
		Find(&addresses).Error
	return addresses, err
}

func (r *AddressRepository) SetNonDefault(ctx context.Context, userID string, excludeID interface{}) error {
	query := r.db.WithContext(ctx).Model(&model.Address{}).
		Where("user_id = ? AND is_default = ?", userID, true)
	if excludeID != nil {
		query = query.Where("id != ?", excludeID)
	}
	return query.Update("is_default", false).Error
}
