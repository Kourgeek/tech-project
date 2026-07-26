package repository

import (
	"context"

	"gorm.io/gorm"
	"payment-service/internal/model"
)

type PaymentMethodRepository struct {
	db *gorm.DB
}

func NewPaymentMethodRepository(db *gorm.DB) *PaymentMethodRepository {
	return &PaymentMethodRepository{db: db}
}

func (r *PaymentMethodRepository) Create(ctx context.Context, pm *model.PaymentMethod) error {
	return r.db.WithContext(ctx).Create(pm).Error
}

func (r *PaymentMethodRepository) GetByID(ctx context.Context, id string) (*model.PaymentMethod, error) {
	var pm model.PaymentMethod
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&pm).Error
	if err != nil {
		return nil, err
	}
	return &pm, nil
}

func (r *PaymentMethodRepository) GetByUser(ctx context.Context, userID string) ([]model.PaymentMethod, error) {
	var pms []model.PaymentMethod
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("is_default DESC, created_at DESC").Find(&pms).Error
	if err != nil {
		return nil, err
	}
	return pms, nil
}

func (r *PaymentMethodRepository) UpdateDefault(ctx context.Context, userID, methodID string) error {
	first := r.db.WithContext(ctx)
	first.Where("user_id = ? AND is_default = true", userID).Update("is_default", false)
	return first.Model(&model.PaymentMethod{}).Where("id = ? AND user_id = ?", methodID, userID).Update("is_default", true).Error
}
