package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"seller-service/internal/model"
)

// SellerRepository handles database operations for sellers.
type SellerRepository struct {
	pool *pgxpool.Pool
}

// NewSellerRepository creates a new SellerRepository.
func NewSellerRepository(pool *pgxpool.Pool) *SellerRepository {
	return &SellerRepository{pool: pool}
}

// Create inserts a new seller into the database.
func (r *SellerRepository) Create(ctx context.Context, seller *model.Seller) error {
	query := `
		INSERT INTO sellers (id, user_id, business_name, business_description, tax_id, logo_url,
		                     status, rating, total_ratings, total_sales, total_products,
		                     verification_doc_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`
	_, err := r.pool.Exec(ctx, query,
		seller.ID, seller.UserID, seller.BusinessName, seller.BusinessDescription,
		seller.TaxID, seller.LogoURL, seller.Status, seller.Rating, seller.TotalRatings,
		seller.TotalSales, seller.TotalProducts, seller.VerificationDocURL,
		seller.CreatedAt, seller.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create seller: %w", err)
	}
	return nil
}

// GetByID retrieves a seller by ID.
func (r *SellerRepository) GetByID(ctx context.Context, id string) (*model.Seller, error) {
	query := `
		SELECT id, user_id, business_name, business_description, tax_id, logo_url, status,
		       rating, total_ratings, total_sales, total_products, verification_doc_url,
		       created_at, updated_at
		FROM sellers WHERE id = $1
	`
	seller := &model.Seller{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&seller.ID, &seller.UserID, &seller.BusinessName, &seller.BusinessDescription,
		&seller.TaxID, &seller.LogoURL, &seller.Status, &seller.Rating, &seller.TotalRatings,
		&seller.TotalSales, &seller.TotalProducts, &seller.VerificationDocURL,
		&seller.CreatedAt, &seller.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get seller: %w", err)
	}
	return seller, nil
}

// GetByUserID retrieves a seller by user ID.
func (r *SellerRepository) GetByUserID(ctx context.Context, userID string) (*model.Seller, error) {
	query := `
		SELECT id, user_id, business_name, business_description, tax_id, logo_url, status,
		       rating, total_ratings, total_sales, total_products, verification_doc_url,
		       created_at, updated_at
		FROM sellers WHERE user_id = $1
	`
	seller := &model.Seller{}
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&seller.ID, &seller.UserID, &seller.BusinessName, &seller.BusinessDescription,
		&seller.TaxID, &seller.LogoURL, &seller.Status, &seller.Rating, &seller.TotalRatings,
		&seller.TotalSales, &seller.TotalProducts, &seller.VerificationDocURL,
		&seller.CreatedAt, &seller.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get seller by user_id: %w", err)
	}
	return seller, nil
}

// Update updates an existing seller.
func (r *SellerRepository) Update(ctx context.Context, seller *model.Seller) error {
	query := `
		UPDATE sellers SET business_name = $1, business_description = $2, tax_id = $3,
		                   logo_url = $4, updated_at = $5
		WHERE id = $6
	`
	_, err := r.pool.Exec(ctx, query,
		seller.BusinessName, seller.BusinessDescription, seller.TaxID,
		seller.LogoURL, time.Now().UTC(), seller.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update seller: %w", err)
	}
	return nil
}

// UpdateStatus updates the status of a seller.
func (r *SellerRepository) UpdateStatus(ctx context.Context, sellerID, status string) error {
	query := `
		UPDATE sellers SET status = $1, updated_at = $2 WHERE id = $3
	`
	_, err := r.pool.Exec(ctx, query, status, time.Now().UTC(), sellerID)
	if err != nil {
		return fmt.Errorf("failed to update seller status: %w", err)
	}
	return nil
}

// UpdateSales updates the total sales count.
func (r *SellerRepository) UpdateSales(ctx context.Context, sellerID string, amount float64) error {
	query := `
		UPDATE sellers SET total_sales = total_sales + 1,
		                   rating = CASE WHEN total_ratings = 0 THEN 5.0
		                                 ELSE (rating * total_ratings + 5.0) / (total_ratings + 1)
		                           END,
		                   total_ratings = total_ratings + 1,
		                   updated_at = $2
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query, sellerID, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("failed to update sales: %w", err)
	}
	return nil
}

// Delete marks a seller as deactivated.
func (r *SellerRepository) Delete(ctx context.Context, sellerID string) error {
	query := `
		UPDATE sellers SET status = $1, updated_at = $2 WHERE id = $3
	`
	_, err := r.pool.Exec(ctx, query, model.SellerStatusDeactivated, time.Now().UTC(), sellerID)
	if err != nil {
		return fmt.Errorf("failed to delete seller: %w", err)
	}
	return nil
}

// GetPendingSellerByUserID checks if a user already has a pending seller account.
func (r *SellerRepository) GetPendingSellerByUserID(ctx context.Context, userID string) (*model.Seller, error) {
	query := `
		SELECT id, user_id, business_name, business_description, tax_id, logo_url, status,
		       rating, total_ratings, total_sales, total_products, verification_doc_url,
		       created_at, updated_at
		FROM sellers WHERE user_id = $1 AND status = $2
		LIMIT 1
	`
	seller := &model.Seller{}
	err := r.pool.QueryRow(ctx, query, userID, model.SellerStatusPending).Scan(
		&seller.ID, &seller.UserID, &seller.BusinessName, &seller.BusinessDescription,
		&seller.TaxID, &seller.LogoURL, &seller.Status, &seller.Rating, &seller.TotalRatings,
		&seller.TotalSales, &seller.TotalProducts, &seller.VerificationDocURL,
		&seller.CreatedAt, &seller.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get pending seller: %w", err)
	}
	return seller, nil
}

// CountBySellerID counts products for a seller.
func (r *SellerRepository) CountBySellerID(ctx context.Context, sellerID string) (int64, error) {
	var count int64
	query := "SELECT COUNT(*) FROM products WHERE seller_id = $1"
	err := r.pool.QueryRow(ctx, query, sellerID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count products: %w", err)
	}
	return count, nil
}

// ==================== SellerAccount Repository ====================

// SellerAccountRepository handles database operations for seller accounts.
type SellerAccountRepository struct {
	pool *pgxpool.Pool
}

// NewSellerAccountRepository creates a new SellerAccountRepository.
func NewSellerAccountRepository(pool *pgxpool.Pool) *SellerAccountRepository {
	return &SellerAccountRepository{pool: pool}
}

// Create inserts a new seller account.
func (r *SellerAccountRepository) Create(ctx context.Context, account *model.SellerAccount) error {
	query := `
		INSERT INTO seller_accounts (id, seller_id, bank_name, account_number, routing_number,
		                             account_holder_name, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.pool.Exec(ctx, query,
		account.ID, account.SellerID, account.BankName, account.AccountNumber,
		account.RoutingNumber, account.AccountHolderName, account.Status,
		account.CreatedAt, account.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create seller account: %w", err)
	}
	return nil
}

// GetByID retrieves a seller account by ID.
func (r *SellerAccountRepository) GetByID(ctx context.Context, id string) (*model.SellerAccount, error) {
	query := `
		SELECT id, seller_id, bank_name, account_number, routing_number,
		       account_holder_name, status, created_at, updated_at
		FROM seller_accounts WHERE id = $1
	`
	account := &model.SellerAccount{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&account.ID, &account.SellerID, &account.BankName, &account.AccountNumber,
		&account.RoutingNumber, &account.AccountHolderName, &account.Status,
		&account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get seller account: %w", err)
	}
	return account, nil
}

// GetBySellerID retrieves a seller account by seller ID.
func (r *SellerAccountRepository) GetBySellerID(ctx context.Context, sellerID string) (*model.SellerAccount, error) {
	query := `
		SELECT id, seller_id, bank_name, account_number, routing_number,
		       account_holder_name, status, created_at, updated_at
		FROM seller_accounts WHERE seller_id = $1 AND status = $2
		LIMIT 1
	`
	account := &model.SellerAccount{}
	err := r.pool.QueryRow(ctx, query, sellerID, model.AccountStatusActive).Scan(
		&account.ID, &account.SellerID, &account.BankName, &account.AccountNumber,
		&account.RoutingNumber, &account.AccountHolderName, &account.Status,
		&account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get seller account by seller_id: %w", err)
	}
	return account, nil
}

// Update updates an existing seller account.
func (r *SellerAccountRepository) Update(ctx context.Context, account *model.SellerAccount) error {
	query := `
		UPDATE seller_accounts SET bank_name = $1, account_number = $2, routing_number = $3,
		                           account_holder_name = $4, updated_at = $5
		WHERE id = $6
	`
	_, err := r.pool.Exec(ctx, query,
		account.BankName, account.AccountNumber, account.RoutingNumber,
		account.AccountHolderName, time.Now().UTC(), account.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update seller account: %w", err)
	}
	return nil
}

// ==================== SellerDocument Repository ====================

// SellerDocumentRepository handles database operations for seller documents.
type SellerDocumentRepository struct {
	pool *pgxpool.Pool
}

// NewSellerDocumentRepository creates a new SellerDocumentRepository.
func NewSellerDocumentRepository(pool *pgxpool.Pool) *SellerDocumentRepository {
	return &SellerDocumentRepository{pool: pool}
}

// Create inserts a new seller document.
func (r *SellerDocumentRepository) Create(ctx context.Context, doc *model.SellerDocument) error {
	query := `
		INSERT INTO seller_documents (id, seller_id, type, file_url, status,
		                              verification_notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.pool.Exec(ctx, query,
		doc.ID, doc.SellerID, doc.Type, doc.FileURL, doc.Status,
		doc.VerificationNotes, doc.CreatedAt, doc.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create seller document: %w", err)
	}
	return nil
}

// GetByID retrieves a document by ID.
func (r *SellerDocumentRepository) GetByID(ctx context.Context, id string) (*model.SellerDocument, error) {
	query := `
		SELECT id, seller_id, type, file_url, status, verification_notes,
		       created_at, updated_at
		FROM seller_documents WHERE id = $1
	`
	doc := &model.SellerDocument{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&doc.ID, &doc.SellerID, &doc.Type, &doc.FileURL, &doc.Status,
		&doc.VerificationNotes, &doc.CreatedAt, &doc.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get seller document: %w", err)
	}
	return doc, nil
}

// ListBySellerID retrieves documents for a seller with pagination.
func (r *SellerDocumentRepository) ListBySellerID(ctx context.Context, sellerID, docType, status string, page, pageSize int) ([]*model.SellerDocument, int64, error) {
	var total int64
	var countQuery string
	var dataQuery string

	if docType != "" && status != "" {
		countQuery = "SELECT COUNT(*) FROM seller_documents WHERE seller_id = $1 AND type = $2 AND status = $3"
		dataQuery = `
			SELECT id, seller_id, type, file_url, status, verification_notes,
			       created_at, updated_at
			FROM seller_documents WHERE seller_id = $1 AND type = $2 AND status = $3
			ORDER BY created_at DESC LIMIT $4 OFFSET $5
		`
		_, err := r.pool.Exec(ctx, countQuery, sellerID, docType, status)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to count documents: %w", err)
		}
		_ = countQuery
		rows, err := r.pool.Query(ctx, dataQuery, sellerID, docType, status, pageSize, (page-1)*pageSize)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to query documents: %w", err)
		}
		defer rows.Close()
		return scanDocuments(rows)
	}

	if docType != "" {
		countQuery = "SELECT COUNT(*) FROM seller_documents WHERE seller_id = $1 AND type = $2"
		dataQuery = `
			SELECT id, seller_id, type, file_url, status, verification_notes,
			       created_at, updated_at
			FROM seller_documents WHERE seller_id = $1 AND type = $2
			ORDER BY created_at DESC LIMIT $3 OFFSET $4
		`
	} else if status != "" {
		countQuery = "SELECT COUNT(*) FROM seller_documents WHERE seller_id = $1 AND status = $2"
		dataQuery = `
			SELECT id, seller_id, type, file_url, status, verification_notes,
			       created_at, updated_at
			FROM seller_documents WHERE seller_id = $1 AND status = $2
			ORDER BY created_at DESC LIMIT $3 OFFSET $4
		`
	} else {
		countQuery = "SELECT COUNT(*) FROM seller_documents WHERE seller_id = $1"
		dataQuery = `
			SELECT id, seller_id, type, file_url, status, verification_notes,
			       created_at, updated_at
			FROM seller_documents WHERE seller_id = $1
			ORDER BY created_at DESC LIMIT $2 OFFSET $3
		`
	}

	err := r.pool.QueryRow(ctx, countQuery, sellerID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count documents: %w", err)
	}

	var rows *pgxpool.Rows
	if docType != "" && status != "" {
		rows, err = r.pool.Query(ctx, dataQuery, sellerID, docType, status, pageSize, (page-1)*pageSize)
	} else if docType != "" {
		rows, err = r.pool.Query(ctx, dataQuery, sellerID, docType, pageSize, (page-1)*pageSize)
	} else if status != "" {
		rows, err = r.pool.Query(ctx, dataQuery, sellerID, status, pageSize, (page-1)*pageSize)
	} else {
		rows, err = r.pool.Query(ctx, dataQuery, sellerID, pageSize, (page-1)*pageSize)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query documents: %w", err)
	}
	defer rows.Close()

	docs, err := scanDocuments(rows)
	if err != nil {
		return nil, 0, err
	}
	return docs, total, nil
}

// UpdateStatus updates the status of a document.
func (r *SellerDocumentRepository) UpdateStatus(ctx context.Context, docID, status, notes string) error {
	query := `
		UPDATE seller_documents SET status = $1, verification_notes = $2, updated_at = $3
		WHERE id = $4
	`
	_, err := r.pool.Exec(ctx, query, status, notes, time.Now().UTC(), docID)
	if err != nil {
		return fmt.Errorf("failed to update document status: %w", err)
	}
	return nil
}

// GetBySellerAndType retrieves a document by seller ID and type.
func (r *SellerDocumentRepository) GetBySellerAndType(ctx context.Context, sellerID, docType string) (*model.SellerDocument, error) {
	query := `
		SELECT id, seller_id, type, file_url, status, verification_notes,
		       created_at, updated_at
		FROM seller_documents WHERE seller_id = $1 AND type = $2
		ORDER BY created_at DESC LIMIT 1
	`
	doc := &model.SellerDocument{}
	err := r.pool.QueryRow(ctx, query, sellerID, docType).Scan(
		&doc.ID, &doc.SellerID, &doc.Type, &doc.FileURL, &doc.Status,
		&doc.VerificationNotes, &doc.CreatedAt, &doc.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get document by seller_id and type: %w", err)
	}
	return doc, nil
}

func scanDocuments(rows interface {
	Next() bool
	Scan(...interface{}) error
	Close()
}) ([]*model.SellerDocument, error) {
	var docs []*model.SellerDocument
	for rows.Next() {
		doc := &model.SellerDocument{}
		err := rows.Scan(
			&doc.ID, &doc.SellerID, &doc.Type, &doc.FileURL, &doc.Status,
			&doc.VerificationNotes, &doc.CreatedAt, &doc.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}
