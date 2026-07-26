package model

import (
	"time"

	"github.com/google/uuid"
	paymentv1 "projects/payment-service/proto/gen/payment/v1"
)

type PaymentStatus paymentv1.PaymentStatus

const (
	PaymentStatusPending      PaymentStatus = 1
	PaymentStatusCreated      PaymentStatus = 2
	PaymentStatusProcessing   PaymentStatus = 3
	PaymentStatusCompleted    PaymentStatus = 4
	PaymentStatusFailed       PaymentStatus = 5
	PaymentStatusRefunded     PaymentStatus = 6
	PaymentStatusPartiallyRefunded PaymentStatus = 7
	PaymentStatusCancelled   PaymentStatus = 8
)

type PaymentProvider paymentv1.PaymentProvider

const (
	PaymentProviderStripe    PaymentProvider = 1
	PaymentProviderYooMoney  PaymentProvider = 2
)

type Payment struct {
	ID                string        `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	OrderID           string        `gorm:"type:uuid;not null;index" json:"order_id"`
	UserID            string        `gorm:"type:uuid;not null;index" json:"user_id"`
	Amount            int64         `gorm:"not null" json:"amount"`
	Currency          string        `gorm:"size:3;not null" json:"currency"`
	Status            string        `gorm:"size:50;not null;default:pending" json:"status"`
	Provider          string        `gorm:"size:50" json:"provider"`
	ProviderPaymentID string        `gorm:"size:255" json:"provider_payment_id"`
	ProviderError     string        `gorm:"type:text" json:"provider_error"`
	PaymentMethodID   string        `gorm:"type:uuid" json:"payment_method_id"`
	CreatedAt         time.Time     `gorm:"autoCreateTime;not null" json:"created_at"`
	UpdatedAt         time.Time     `gorm:"autoUpdateTime;not null" json:"updated_at"`
	PaidAt            *time.Time    `gorm:"" json:"paid_at"`
}

func (Payment) TableName() string {
	return "payments"
}

func (p *Payment) ToProto() *paymentv1.Payment {
	paidAt := (*paymentv1.Timestamp)(nil)
	if p.PaidAt != nil {
		ts := toProtoTimestamp(*p.PaidAt)
		paidAt = &ts
	}
	return &paymentv1.Payment{
		Id:                p.ID,
		OrderId:           p.OrderID,
		UserId:            p.UserID,
		Amount:            p.Amount,
		Currency:          p.Currency,
		Status:            paymentv1.PaymentStatus(p.Status),
		Provider:          paymentv1.PaymentProvider(p.Provider),
		ProviderPaymentId: p.ProviderPaymentID,
		ProviderError:     p.ProviderError,
		PaymentMethodId:   p.PaymentMethodID,
		CreatedAt:         toProtoTimestamp(p.CreatedAt),
		UpdatedAt:         toProtoTimestamp(p.UpdatedAt),
		PaidAt:            paidAt,
	}
}

type PaymentMethod struct {
	ID        string       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID    string       `gorm:"type:uuid;not null;index" json:"user_id"`
	Type      string       `gorm:"size:50;not null" json:"type"`
	LastFour  string       `gorm:"size:4" json:"last_four"`
	Expiry    string       `gorm:"size:7" json:"expiry"`
	IsDefault bool         `gorm:"default:false" json:"is_default"`
	CreatedAt time.Time    `gorm:"autoCreateTime;not null" json:"created_at"`
}

func (PaymentMethod) TableName() string {
	return "payment_methods"
}

func (pm *PaymentMethod) ToProto() *paymentv1.PaymentMethod {
	return &paymentv1.PaymentMethod{
		Id:        pm.ID,
		UserId:    pm.UserID,
		Type:      paymentv1.PaymentMethodType(pm.Type),
		LastFour:  pm.LastFour,
		Expiry:    pm.Expiry,
		IsDefault: pm.IsDefault,
		CreatedAt: toProtoTimestamp(pm.CreatedAt),
	}
}

type Refund struct {
	ID               string     `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	PaymentID        string     `gorm:"type:uuid;not null;index" json:"payment_id"`
	UserID           string     `gorm:"type:uuid;not null" json:"user_id"`
	Amount           int64      `gorm:"not null" json:"amount"`
	Currency         string     `gorm:"size:3;not null" json:"currency"`
	Status           string     `gorm:"size:50;not null;default:pending" json:"status"`
	ProviderRefundID string     `gorm:"size:255" json:"provider_refund_id"`
	Reason           string     `gorm:"type:text" json:"reason"`
	CreatedAt        time.Time  `gorm:"autoCreateTime;not null" json:"created_at"`
	RefundedAt       *time.Time `gorm:"" json:"refunded_at"`
}

func (Refund) TableName() string {
	return "refunds"
}

func (r *Refund) ToProto() *paymentv1.Refund {
	refundedAt := (*paymentv1.Timestamp)(nil)
	if r.RefundedAt != nil {
		ts := toProtoTimestamp(*r.RefundedAt)
		refundedAt = &ts
	}
	return &paymentv1.Refund{
		Id:               r.ID,
		PaymentId:        r.PaymentID,
		UserId:           r.UserID,
		Amount:           r.Amount,
		Currency:         r.Currency,
		Status:           r.Status,
		ProviderRefundId: r.ProviderRefundID,
		Reason:           r.Reason,
		CreatedAt:        toProtoTimestamp(r.CreatedAt),
		RefundedAt:       refundedAt,
	}
}

func toProtoTimestamp(t time.Time) paymentv1.Timestamp {
	return paymentv1.Timestamp{
		Seconds: t.Unix(),
		Nanos:   int32(t.Nanosecond()),
	}
}

func NewID() string {
	return uuid.New().String()
}
