package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Seller statuses: pending, active, suspended, rejected
const (
	SellerStatusPending     = "pending"
	SellerStatusActive      = "active"
	SellerStatusSuspended   = "suspended"
	SellerStatusRejected    = "rejected"
	SellerStatusDeactivated = "deactivated"
)

// Seller represents a seller in the marketplace.
type Seller struct {
	ID                string    `db:"id" json:"id"`
	UserID            string    `db:"user_id" json:"user_id"`
	BusinessName      string    `db:"business_name" json:"business_name"`
	BusinessDescription string  `db:"business_description" json:"business_description"`
	TaxID             string    `db:"tax_id" json:"tax_id"`
	LogoURL           string    `db:"logo_url" json:"logo_url"`
	Status            string    `db:"status" json:"status"`
	Rating            float64   `db:"rating" json:"rating"`
	TotalRatings      int32     `db:"total_ratings" json:"total_ratings"`
	TotalSales        int64     `db:"total_sales" json:"total_sales"`
	TotalProducts     int64     `db:"total_products" json:"total_products"`
	VerificationDocURL string   `db:"verification_doc_url" json:"verification_doc_url"`
	CreatedAt         time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`
}

// SellerAccount represents bank account details for a seller.
type SellerAccount struct {
	ID                string    `db:"id" json:"id"`
	SellerID          string    `db:"seller_id" json:"seller_id"`
	BankName          string    `db:"bank_name" json:"bank_name"`
	AccountNumber     string    `db:"account_number" json:"account_number"`
	RoutingNumber     string    `db:"routing_number" json:"routing_number"`
	AccountHolderName string    `db:"account_holder_name" json:"account_holder_name"`
	Status            string    `db:"status" json:"status"`
	CreatedAt         time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`
}

// SellerDocument represents a document uploaded by a seller.
type SellerDocument struct {
	ID               string    `db:"id" json:"id"`
	SellerID         string    `db:"seller_id" json:"seller_id"`
	Type             string    `db:"type" json:"type"`
	FileURL          string    `db:"file_url" json:"file_url"`
	Status           string    `db:"status" json:"status"`
	VerificationNotes string   `db:"verification_notes" json:"verification_notes"`
	CreatedAt        time.Time `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time `db:"updated_at" json:"updated_at"`
}

// Document statuses
const (
	DocumentStatusPending    = "pending"
	DocumentStatusApproved   = "approved"
	DocumentStatusRejected   = "rejected"
	DocumentStatusExpired    = "expired"
)

// Account statuses
const (
	AccountStatusPending   = "pending"
	AccountStatusActive    = "active"
	AccountStatusInactive  = "inactive"
)

// JSONMap is a helper for JSON columns
type JSONMap map[string]interface{}

func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	bytes, err := json.Marshal(j)
	if err != nil {
		return nil, fmt.Errorf("JSONMap Value error: %w", err)
	}
	return string(bytes), nil
}

func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = make(map[string]interface{})
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("JSONMap Scan: invalid value type")
	}
	if len(bytes) == 0 {
		*j = make(map[string]interface{})
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// NewSeller creates a new Seller with default values.
func NewSeller(userID, businessName, businessDescription, taxID, logoURL string) *Seller {
	return &Seller{
		ID:                uuid.New().String(),
		UserID:            userID,
		BusinessName:      businessName,
		BusinessDescription: businessDescription,
		TaxID:             taxID,
		LogoURL:           logoURL,
		Status:            SellerStatusPending,
		Rating:            0,
		TotalRatings:      0,
		TotalSales:        0,
		TotalProducts:     0,
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
	}
}

// NewSellerAccount creates a new SellerAccount with default values.
func NewSellerAccount(sellerID, bankName, accountNumber, routingNumber, accountHolderName string) *SellerAccount {
	now := time.Now().UTC()
	return &SellerAccount{
		ID:                uuid.New().String(),
		SellerID:          sellerID,
		BankName:          bankName,
		AccountNumber:     accountNumber,
		RoutingNumber:     routingNumber,
		AccountHolderName: accountHolderName,
		Status:            AccountStatusPending,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

// NewSellerDocument creates a new SellerDocument with default values.
func NewSellerDocument(sellerID, docType, fileURL string) *SellerDocument {
	now := time.Now().UTC()
	return &SellerDocument{
		ID:        uuid.New().String(),
		SellerID:  sellerID,
		Type:      docType,
		FileURL:   fileURL,
		Status:    DocumentStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
