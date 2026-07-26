package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"payment-service/internal/model"
)

func InitGorm(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, nil
}

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.Payment{},
		&model.PaymentMethod{},
		&model.Refund{},
	); err != nil {
		return err
	}

	db.Exec(`CREATE INDEX IF NOT EXISTS idx_payments_order ON payments(order_id)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_payments_user ON payments(user_id)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_payments_provider ON payments(provider_payment_id)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_refunds_payment ON refunds(payment_id)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_refunds_user ON refunds(user_id)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_payment_methods_user ON payment_methods(user_id)`)

	return nil
}
