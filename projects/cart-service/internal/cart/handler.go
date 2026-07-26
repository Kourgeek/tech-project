package cart

import (
	"context"
	"fmt"
	"log/slog"

	"cart-service/proto/gen/cart/v1"
	pb "cart-service/proto/gen/cart/v1"
)

type CartHandler struct {
	pb.UnimplementedCartServiceServer
	service *Service
}

func NewCartHandler(service *Service) *CartHandler {
	return &CartHandler{service: service}
}

func (h *CartHandler) GetCart(ctx context.Context, req *pb.GetCartRequest) (*pb.Cart, error) {
	if req.UserId == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	slog.Info("GetCart request", "user_id", req.UserId)
	return h.service.GetCart(ctx, req.UserId)
}

func (h *CartHandler) AddItem(ctx context.Context, req *pb.AddItemRequest) (*pb.CartItem, error) {
	if req.UserId == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	if req.ProductId == "" {
		return nil, fmt.Errorf("product_id is required")
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}

	slog.Info("AddItem request", "user_id", req.UserId, "product_id", req.ProductId, "quantity", req.Quantity)
	return h.service.AddItem(ctx, req.UserId, req.ProductId, req.Quantity)
}

func (h *CartHandler) UpdateItem(ctx context.Context, req *pb.UpdateItemRequest) (*pb.CartItem, error) {
	if req.UserId == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	if req.ProductId == "" {
		return nil, fmt.Errorf("product_id is required")
	}

	slog.Info("UpdateItem request", "user_id", req.UserId, "product_id", req.ProductId, "quantity", req.Quantity)
	return h.service.UpdateItem(ctx, req.UserId, req.ProductId, req.Quantity)
}

func (h *CartHandler) RemoveItem(ctx context.Context, req *pb.RemoveItemRequest) (*pb.Empty, error) {
	if req.UserId == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	if req.ProductId == "" {
		return nil, fmt.Errorf("product_id is required")
	}

	slog.Info("RemoveItem request", "user_id", req.UserId, "product_id", req.ProductId)
	if err := h.service.RemoveItem(ctx, req.UserId, req.ProductId); err != nil {
		return nil, err
	}
	return &pb.Empty{}, nil
}

func (h *CartHandler) ClearCart(ctx context.Context, req *pb.ClearCartRequest) (*pb.Empty, error) {
	if req.UserId == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	slog.Info("ClearCart request", "user_id", req.UserId)
	if err := h.service.ClearCart(ctx, req.UserId); err != nil {
		return nil, err
	}
	return &pb.Empty{}, nil
}

func (h *CartHandler) SaveForLater(ctx context.Context, req *pb.SaveForLaterRequest) (*pb.SavedItem, error) {
	if req.UserId == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	if req.ProductId == "" {
		return nil, fmt.Errorf("product_id is required")
	}

	slog.Info("SaveForLater request", "user_id", req.UserId, "product_id", req.ProductId)
	return h.service.SaveForLater(ctx, req.UserId, req.ProductId)
}

func (h *CartHandler) MoveToCart(ctx context.Context, req *pb.MoveToCartRequest) (*pb.CartItem, error) {
	if req.UserId == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	if req.ProductId == "" {
		return nil, fmt.Errorf("product_id is required")
	}

	slog.Info("MoveToCart request", "user_id", req.UserId, "product_id", req.ProductId)
	return h.service.MoveToCart(ctx, req.UserId, req.ProductId)
}
