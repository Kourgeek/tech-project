package repository

import (
	"context"

	"gorm.io/gorm"
	"payment-service/internal/model"
)

type RefundRepository struct {
	db *gorm.DB
}

func NewRefundRepository(db *gorm.DB) *RefundRepository {
	return &RefundRepository{db: db}
}

func (r *RefundRepository) Create(ctx context.Context, refund *model.Refund) error {
	return r.db.WithContext(ctx).Create(refund).Error
}

func (r *RefundRepository) GetByID(ctx context.Context, id string) (*model.Refund, error) {
	var refund model.Refund
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&refund).Error
	if err != nil {
		return nil, err
	}
	return &refund, nil
}

func (r *RefundRepository) Update(ctx context.Context, refund *model.Refund) error {
	return r.db.WithContext(ctx).Save(refund).Error
}

func (r *RefundRepository) UpdateStatus(ctx context.Context, id, status string) error {
	return r.db.WithContext(ctx).Model(&model.Refund{}).Where("id = ?", id).Update("status", status).Error
}
