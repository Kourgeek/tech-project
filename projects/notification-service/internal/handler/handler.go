package handler

import (
	"context"
	"log/slog"

	"notification-service/internal/notification"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	notificationv1 "projects/notification-service/proto/gen/notification/v1"
)

// NotificationHandler implements the NotificationService gRPC service.
type NotificationHandler struct {
	notificationv1.UnimplementedNotificationServiceServer
	svc *notification.Service
	repo  notification.Repository
}

// NewNotificationHandler creates a new NotificationHandler.
func NewNotificationHandler(svc *notification.Service, repo notification.Repository) *NotificationHandler {
	return &NotificationHandler{
		svc: svc,
		repo: repo,
	}
}

// SendNotification handles the SendNotification gRPC request.
func (h *NotificationHandler) SendNotification(ctx context.Context, req *notificationv1.SendNotificationRequest) (*notificationv1.Notification, error) {
	slog.Info("SendNotification request",
		"user_id", req.GetUserId(),
		"type", req.GetType(),
		"channel", req.GetChannel(),
	)

	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if req.GetType() == "" {
		return nil, status.Error(codes.InvalidArgument, "type is required")
	}
	if req.GetChannel() == "" {
		return nil, status.Error(codes.InvalidArgument, "channel is required")
	}

	input := &notification.SendNotificationInput{
		UserID:   req.GetUserId(),
		Type:     req.GetType(),
		Channel:  req.GetChannel(),
		Template: req.GetTemplate(),
		Data:     req.GetData(),
	}

	result, err := h.svc.SendNotification(ctx, input)
	if err != nil {
		slog.Error("SendNotification failed", "error", err)
		return nil, status.Errorf(codes.Internal, "failed to send notification: %v", err)
	}

	slog.Info("Notification sent successfully", "notification_id", result.ID)
	return toProtoNotification(result), nil
}

// GetUserNotifications handles the GetUserNotifications gRPC request.
func (h *NotificationHandler) GetUserNotifications(ctx context.Context, req *notificationv1.GetUserNotificationsRequest) (*notificationv1.GetUserNotificationsResponse, error) {
	slog.Info("GetUserNotifications request",
		"user_id", req.GetUserId(),
		"page", req.GetPage(),
		"page_size", req.GetPageSize(),
	)

	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	input := &notification.GetUserNotificationsInput{
		UserID:   req.GetUserId(),
		Page:     int(req.GetPage()),
		PageSize: int(req.GetPageSize()),
		Type:     req.GetType(),
	}

	notifications, total, err := h.svc.GetUserNotifications(ctx, input)
	if err != nil {
		slog.Error("GetUserNotifications failed", "error", err)
		return nil, status.Errorf(codes.Internal, "failed to get notifications: %v", err)
	}

	protoNotifications := make([]*notificationv1.Notification, 0, len(notifications))
	for _, n := range notifications {
		protoNotifications = append(protoNotifications, toProtoNotificationRecord(&n))
	}

	totalPages := int32(total / int64(req.GetPageSize()))
	if total%int64(req.GetPageSize()) > 0 {
		totalPages++
	}

	return &notificationv1.GetUserNotificationsResponse{
		Notifications: protoNotifications,
		Pagination: &notificationv1.Pagination{
			Page:       req.GetPage(),
			PageSize:   req.GetPageSize(),
			Total:      int32(total),
			TotalPages: totalPages,
		},
	}, nil
}

// UpdateNotificationPreferences handles the UpdateNotificationPreferences gRPC request.
func (h *NotificationHandler) UpdateNotificationPreferences(ctx context.Context, req *notificationv1.UpdateNotificationPreferencesRequest) (*notificationv1.NotificationPreferences, error) {
	slog.Info("UpdateNotificationPreferences request",
		"user_id", req.GetUserId(),
		"channel", req.GetChannel(),
		"enabled", req.GetEnabled(),
	)

	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if req.GetChannel() == "" {
		return nil, status.Error(codes.InvalidArgument, "channel is required")
	}

	err := h.svc.UpdateNotificationPreferences(ctx, req.GetUserId(), req.GetChannel(), req.GetEnabled())
	if err != nil {
		slog.Error("UpdateNotificationPreferences failed", "error", err)
		return nil, status.Errorf(codes.Internal, "failed to update preferences: %v", err)
	}

	prefs, err := h.repo.GetPreferences(ctx, req.GetUserId())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get updated preferences: %v", err)
	}

	return toProtoPreferences(prefs), nil
}

// toProtoNotification converts a NotificationModel to a protobuf Notification.
func toProtoNotification(n *notification.NotificationModel) *notificationv1.Notification {
	proto := &notificationv1.Notification{
		Id:        n.ID,
		UserId:    n.UserID,
		Type:      n.Type,
		Channel:   n.Channel,
		Template:  n.Template,
		Title:     n.Title,
		Body:      n.Body,
		Recipient: n.Recipient,
		Status:    n.Status,
		CreatedAt: n.CreatedAt.Unix(),
		Metadata:  n.Metadata,
	}

	if n.DeliveredAt != nil {
		proto.DeliveredAt = n.DeliveredAt.Unix()
	}

	return proto
}

// toProtoNotificationRecord converts a NotificationRecord to a protobuf Notification.
func toProtoNotificationRecord(n *notification.NotificationRecord) *notificationv1.Notification {
	proto := &notificationv1.Notification{
		Id:          n.ID,
		UserId:      n.UserID,
		Type:        n.Type,
		Channel:     n.Channel,
		Template:    n.Template,
		Title:       n.Title,
		Body:        n.Body,
		Recipient:   n.Recipient,
		Status:      n.Status,
		CreatedAt:   n.CreatedAt,
		DeliveredAt: n.DeliveredAt,
		Metadata:    n.Metadata,
	}

	return proto
}

// toProtoPreferences converts NotificationPreferences to protobuf.
func toProtoPreferences(p *notification.NotificationPreferences) *notificationv1.NotificationPreferences {
	return &notificationv1.NotificationPreferences{
		UserId: p.UserID,
		Email: &notificationv1.EmailPreferences{
			Enabled: p.EmailEnabled,
		},
		Push: &notificationv1.PushPreferences{
			Enabled: p.PushEnabled,
		},
		Sms: &notificationv1.SmsPreferences{
			Enabled: p.SMSEnabled,
		},
		UpdatedAt: p.UpdatedAt.Unix(),
	}
}

// RegisterNotificationService registers the NotificationService on a gRPC server.
func RegisterNotificationService(grpcServer *grpc.Server, handler *NotificationHandler) {
	notificationv1.RegisterNotificationServiceServer(grpcServer, handler)
}
