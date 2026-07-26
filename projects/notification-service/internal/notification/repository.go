package notification

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, notification *NotificationModel) error
	GetByID(ctx context.Context, id string) (*NotificationModel, error)
	GetByUserID(ctx context.Context, userID string, page, pageSize int, filterType string) ([]NotificationRecord, int64, error)
	UpdateStatus(ctx context.Context, id string, status string) error
	UpdateDeliveredAt(ctx context.Context, id string, deliveredAt time.Time) error
	GetPreferences(ctx context.Context, userID string) (*NotificationPreferences, error)
	UpdatePreferences(ctx context.Context, prefs *NotificationPreferences) error
}

type repository struct {
	// In-memory storage for MVP.
	// Replace with PostgreSQL repository in production.
	notifications map[string]*NotificationModel
	preferences   map[string]*NotificationPreferences
}

type inMemoryRepository struct{}

func NewRepository() Repository {
	return &inMemoryRepository{
		notifications: make(map[string]*NotificationModel),
		preferences:   make(map[string]*NotificationPreferences),
	}
}

func (r *inMemoryRepository) Create(ctx context.Context, n *NotificationModel) error {
	if n.ID == "" {
		n.ID = uuid.New().String()
	}
	n.CreatedAt = time.Now().UTC()
	n.Status = string(NotificationStatusPending)
	r.notifications[n.ID] = n
	return nil
}

func (r *inMemoryRepository) GetByID(ctx context.Context, id string) (*NotificationModel, error) {
	n, ok := r.notifications[id]
	if !ok {
		return nil, fmt.Errorf("notification not found: %s", id)
	}
	return n, nil
}

func (r *inMemoryRepository) GetByUserID(ctx context.Context, userID string, page, pageSize int, filterType string) ([]NotificationRecord, int64, error) {
	var all []*NotificationModel
	for _, n := range r.notifications {
		if n.UserID == userID {
			if filterType == "" || n.Type == filterType {
				all = append(all, n)
			}
		}
	}

	total := int64(len(all))
	start := (page - 1) * pageSize
	end := start + pageSize
	if start > len(all) {
		return []NotificationRecord{}, total, nil
	}
	if end > len(all) {
		end = len(all)
	}

	var records []NotificationRecord
	for _, n := range all[start:end] {
		records = append(records, NotificationRecord{
			ID:          n.ID,
			UserID:      n.UserID,
			Type:        n.Type,
			Channel:     n.Channel,
			Template:    n.Template,
			Title:       n.Title,
			Body:        n.Body,
			Recipient:   n.Recipient,
			Status:      n.Status,
			Metadata:    n.Metadata,
			CreatedAt:   n.CreatedAt.Unix(),
			DeliveredAt: 0,
		})
		if n.DeliveredAt != nil {
			records[len(records)-1].DeliveredAt = n.DeliveredAt.Unix()
		}
	}
	return records, total, nil
}

func (r *inMemoryRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	n, ok := r.notifications[id]
	if !ok {
		return fmt.Errorf("notification not found: %s", id)
	}
	n.Status = status
	return nil
}

func (r *inMemoryRepository) UpdateDeliveredAt(ctx context.Context, id string, deliveredAt time.Time) error {
	n, ok := r.notifications[id]
	if !ok {
		return fmt.Errorf("notification not found: %s", id)
	}
	n.DeliveredAt = &deliveredAt
	return nil
}

func (r *inMemoryRepository) GetPreferences(ctx context.Context, userID string) (*NotificationPreferences, error) {
	p, ok := r.preferences[userID]
	if !ok {
		return &NotificationPreferences{
			UserID:       userID,
			EmailEnabled: true,
			PushEnabled:  true,
			SMSEnabled:   false,
			UpdatedAt:    time.Now().UTC(),
		}, nil
	}
	return p, nil
}

func (r *inMemoryRepository) UpdatePreferences(ctx context.Context, prefs *NotificationPreferences) error {
	prefs.UpdatedAt = time.Now().UTC()
	r.preferences[prefs.UserID] = prefs
	return nil
}
