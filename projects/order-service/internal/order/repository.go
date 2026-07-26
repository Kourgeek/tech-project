package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// OrderRepository handles database operations for orders.
type OrderRepository struct {
	pool *pgxpool.Pool
}

// NewOrderRepository creates a new OrderRepository.
func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

// Create inserts a new order and its items into the database.
func (r *OrderRepository) Create(ctx context.Context, order *OrderModel, items []OrderItemInput) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Serialize items to JSON
	itemsJSON, err := json.Marshal(items)
	if err != nil {
		return fmt.Errorf("failed to marshal items: %w", err)
	}

	// Serialize shipping address to JSON
	shippingJSON, err := json.Marshal(order.ShippingAddress)
	if err != nil {
		return fmt.Errorf("failed to marshal shipping address: %w", err)
	}

	query := `
		INSERT INTO orders (id, user_id, cart_id, status, total_amount, currency, items, shipping_address, payment_method, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err = tx.Exec(ctx, query,
		order.ID, order.UserID, order.CartID, order.Status,
		order.TotalAmount, order.Currency, itemsJSON, shippingJSON,
		order.PaymentMethod, order.CreatedAt, order.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	// Insert order items
	for _, item := range items {
		itemQuery := `
			INSERT INTO order_items (id, order_id, product_id, product_name, sku, quantity, unit_price, total_price, image_url)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`
		itemID := fmt.Sprintf("%s-%s", order.ID, item.ProductID)
		_, err = tx.Exec(ctx, itemQuery,
			itemID, order.ID, item.ProductID, item.ProductName, item.SKU,
			item.Quantity, item.UnitPrice, item.UnitPrice*float64(item.Quantity), item.ImageURL,
		)
		if err != nil {
			return fmt.Errorf("failed to create order item: %w", err)
		}
	}

	// Insert status history
	history := order.CreateStatusHistoryEntry("", string(StatusPending), "system", "Order created")
	historyQuery := `
		INSERT INTO order_status_history (id, order_id, from_status, to_status, changed_by, reason, changed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err = tx.Exec(ctx, historyQuery,
		history.ID, history.OrderID, history.FromStatus, history.ToStatus,
		history.ChangedBy, history.Reason, history.ChangedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create status history: %w", err)
	}

	return tx.Commit(ctx)
}

// GetByID retrieves an order by its ID.
func (r *OrderRepository) GetByID(ctx context.Context, id string) (*OrderModel, error) {
	query := `
		SELECT id, user_id, cart_id, status, total_amount, currency, items, shipping_address,
		       payment_method, tracking_number, cancelled_by, cancellation_reason,
		       created_at, updated_at, completed_at, cancelled_at
		FROM orders
		WHERE id = $1
	`
	order := &OrderModel{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&order.ID, &order.UserID, &order.CartID, &order.Status,
		&order.TotalAmount, &order.Currency, &order.Items, &order.ShippingAddress,
		&order.PaymentMethod, &order.TrackingNumber, &order.CancelledBy, &order.CancellationReason,
		&order.CreatedAt, &order.UpdatedAt, &order.CompletedAt, &order.CancelledAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return order, nil
}

// GetByUserID returns paginated orders for a user.
func (r *OrderRepository) GetByUserID(ctx context.Context, userID string, page, pageSize int, status string) ([]*OrderModel, int64, error) {
	var total int64
	var countQuery string
	var dataQuery string

	if status != "" {
		countQuery = "SELECT COUNT(*) FROM orders WHERE user_id = $1 AND status = $2"
		dataQuery = `
			SELECT id, user_id, cart_id, status, total_amount, currency, items, shipping_address,
			       payment_method, tracking_number, cancelled_by, cancellation_reason,
			       created_at, updated_at, completed_at, cancelled_at
			FROM orders
			WHERE user_id = $1 AND status = $2
			ORDER BY created_at DESC
			LIMIT $3 OFFSET $4
		`
		rows, err := r.pool.Query(ctx, dataQuery, userID, status, pageSize, (page-1)*pageSize)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to query orders: %w", err)
		}
		defer rows.Close()
		return scanOrders(rows)
	}

	countQuery = "SELECT COUNT(*) FROM orders WHERE user_id = $1"
	dataQuery = `
		SELECT id, user_id, cart_id, status, total_amount, currency, items, shipping_address,
		       payment_method, tracking_number, cancelled_by, cancellation_reason,
		       created_at, updated_at, completed_at, cancelled_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	// Get total count
	err := r.pool.QueryRow(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	rows, err := r.pool.Query(ctx, dataQuery, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query orders: %w", err)
	}
	defer rows.Close()

	orders, err := scanOrders(rows)
	if err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// UpdateStatus updates the order status and records history.
func (r *OrderRepository) UpdateStatus(ctx context.Context, orderID, newStatus, changedBy, reason string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Get current status
	var currentStatus string
	err = tx.QueryRow(ctx, "SELECT status FROM orders WHERE id = $1", orderID).Scan(&currentStatus)
	if err != nil {
		return fmt.Errorf("failed to get current status: %w", err)
	}

	// Update order status
	_, err = tx.Exec(ctx,
		"UPDATE orders SET status = $1, updated_at = $2 WHERE id = $3",
		newStatus, timeNowUTC(), orderID,
	)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	// Insert status history
	historyID := fmt.Sprintf("%s-%s", orderID, newStatus)
	historyQuery := `
		INSERT INTO order_status_history (id, order_id, from_status, to_status, changed_by, reason, changed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err = tx.Exec(ctx, historyQuery,
		historyID, orderID, currentStatus, newStatus, changedBy, reason, timeNowUTC(),
	)
	if err != nil {
		return fmt.Errorf("failed to insert status history: %w", err)
	}

	// Update completed_at or cancelled_at if applicable
	if newStatus == string(StatusCompleted) {
		_, err = tx.Exec(ctx,
			"UPDATE orders SET completed_at = $1 WHERE id = $2",
			timeNowUTC(), orderID,
		)
	} else if newStatus == string(StatusCancelled) {
		_, err = tx.Exec(ctx,
			"UPDATE orders SET cancelled_at = $1 WHERE id = $2",
			timeNowUTC(), orderID,
		)
	}

	return tx.Commit(ctx)
}

// GetItemsByOrderID retrieves all items for an order.
func (r *OrderRepository) GetItemsByOrderID(ctx context.Context, orderID string) ([]*OrderItemModel, error) {
	query := `
		SELECT id, order_id, product_id, product_name, sku, quantity, unit_price, total_price, image_url
		FROM order_items
		WHERE order_id = $1
		ORDER BY id
	`
	rows, err := r.pool.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to query order items: %w", err)
	}
	defer rows.Close()

	var items []*OrderItemModel
	for rows.Next() {
		item := &OrderItemModel{}
		err := rows.Scan(
			&item.ID, &item.OrderID, &item.ProductID, &item.ProductName, &item.SKU,
			&item.Quantity, &item.UnitPrice, &item.TotalPrice, &item.ImageURL,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}
		items = append(items, item)
	}
	return items, nil
}

// CancelOrder marks an order as cancelled.
func (r *OrderRepository) CancelOrder(ctx context.Context, orderID, userID, reason string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Get current status
	var currentStatus string
	err = tx.QueryRow(ctx, "SELECT status FROM orders WHERE id = $1", orderID).Scan(&currentStatus)
	if err != nil {
		return fmt.Errorf("failed to get current status: %w", err)
	}

	if currentStatus != string(StatusPending) && currentStatus != string(StatusProcessing) {
		return fmt.Errorf("order cannot be cancelled in status: %s", currentStatus)
	}

	// Update order
	_, err = tx.Exec(ctx,
		`UPDATE orders SET status = $1, cancelled_by = $2, cancellation_reason = $3,
		 cancelled_at = $4, updated_at = $5
		 WHERE id = $6`,
		string(StatusCancelled), userID, reason, timeNowUTC(), timeNowUTC(), orderID,
	)
	if err != nil {
		return fmt.Errorf("failed to cancel order: %w", err)
	}

	// Insert status history
	historyID := fmt.Sprintf("%s-%s", orderID, string(StatusCancelled))
	_, err = tx.Exec(ctx,
		`INSERT INTO order_status_history (id, order_id, from_status, to_status, changed_by, reason, changed_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		historyID, orderID, currentStatus, string(StatusCancelled), userID, reason, timeNowUTC(),
	)
	if err != nil {
		return fmt.Errorf("failed to insert cancellation history: %w", err)
	}

	return tx.Commit(ctx)
}

// scanOrders scans rows into a slice of OrderModel.
func scanOrders(rows interface {
	Next() bool
	Scan(...interface{}) error
	Close()
}) ([]*OrderModel, error) {
	var orders []*OrderModel
	for rows.Next() {
		order := &OrderModel{}
		err := rows.Scan(
			&order.ID, &order.UserID, &order.CartID, &order.Status,
			&order.TotalAmount, &order.Currency, &order.Items, &order.ShippingAddress,
			&order.PaymentMethod, &order.TrackingNumber, &order.CancelledBy, &order.CancellationReason,
			&order.CreatedAt, &order.UpdatedAt, &order.CompletedAt, &order.CancelledAt,
		)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, nil
}

// timeNowUTC returns the current UTC time.
func timeNowUTC() time.Time {
	return time.Now().UTC()
}
