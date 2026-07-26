package cart

import (
	"context"
	"fmt"
	"time"

	"cart-service/internal/catalog_client"
	"cart-service/internal/redis_client"

	"github.com/google/uuid"
	pb "cart-service/proto/gen/cart/v1"
)

type Service struct {
	redisClient    *redis_client.Client
	catalogClient  catalog_client.CatalogClient
	cartTTL        time.Duration
	savedTTL       time.Duration
}



func New(redisClient *redis_client.Client, catalogClient catalog_client.CatalogClient, cartTTL, savedTTL time.Duration) *Service {
	return &Service{
		redisClient:   redisClient,
		catalogClient: catalogClient,
		cartTTL:       cartTTL,
		savedTTL:      savedTTL,
	}
}

func (s *Service) GetCart(ctx context.Context, userID string) (*pb.Cart, error) {
	items, err := s.redisClient.GetCartItems(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items: %w", err)
	}

	if items == nil || len(items) == 0 {
		return &pb.Cart{
			UserId:      userID,
			Items:       []*pb.CartItem{},
			TotalItems:  0,
			TotalPrice:  0,
			UpdatedAt:   &pb.Timestamp{Seconds: time.Now().Unix()},
		}, nil
	}

	enrichedItems, totalPrice, err := s.enrichCartItems(ctx, userID, items)
	if err != nil {
		return nil, fmt.Errorf("failed to enrich cart items: %w", err)
	}

	totalItems := 0
	for _, item := range enrichedItems {
		totalItems += int(item.Quantity)
	}

	return &pb.Cart{
		UserId:      userID,
		Items:       enrichedItems,
		TotalItems:  int32(totalItems),
		TotalPrice:  totalPrice,
		UpdatedAt:   &pb.Timestamp{Seconds: time.Now().Unix()},
	}, nil
}

func (s *Service) AddItem(ctx context.Context, userID, productID string, quantity int32) (*pb.CartItem, error) {
	if quantity <= 0 {
		quantity = 1
	}

	product, err := s.catalogClient.GetProduct(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("product validation failed: %w", err)
	}

	if !product.IsActive {
		return nil, fmt.Errorf("product is not active")
	}

	if product.Status != "active" {
		return nil, fmt.Errorf("product is not available")
	}

	existingItems, err := s.redisClient.GetCartItems(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items: %w", err)
	}

	if existingItems == nil {
		existingItems = []map[string]interface{}{}
	}

	for i, item := range existingItems {
		if item["product_id"] == productID {
			existingItems[i]["quantity"] = int(item["quantity"].(float64)) + int(quantity)
			existingItems[i]["subtotal"] = existingItems[i]["quantity"].(float64) * item["unit_price"].(float64)
			existingItems[i]["updated_at"] = time.Now().Unix()

			if err := s.saveCartToRedis(ctx, userID, existingItems); err != nil {
				return nil, fmt.Errorf("failed to save cart: %w", err)
			}

			return s.mapToCartItem(existingItems[i], userID), nil
		}
	}

	itemID := uuid.New().String()
	unitPrice := product.Price
	if product.CompareAtPrice > 0 {
		unitPrice = product.CompareAtPrice
	}

	newItem := map[string]interface{}{
		"id":             itemID,
		"user_id":        userID,
		"product_id":     productID,
		"product_name":   product.Name,
		"product_sku":    product.Sku,
		"product_image_url": product.ImageUrls,
		"unit_price":     unitPrice,
		"quantity":        quantity,
		"subtotal":        float64(quantity) * unitPrice,
		"status":         "in_cart",
		"created_at":     time.Now().Unix(),
		"updated_at":     time.Now().Unix(),
	}

	existingItems = append(existingItems, newItem)

	if err := s.saveCartToRedis(ctx, userID, existingItems); err != nil {
		return nil, fmt.Errorf("failed to save cart: %w", err)
	}

	return s.mapToCartItem(newItem, userID), nil
}

func (s *Service) UpdateItem(ctx context.Context, userID, productID string, quantity int32) (*pb.CartItem, error) {
	if quantity <= 0 {
		return nil, fmt.Errorf("quantity must be greater than 0")
	}

	product, err := s.catalogClient.GetProduct(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("product validation failed: %w", err)
	}

	if !product.IsActive {
		return nil, fmt.Errorf("product is not active")
	}

	items, err := s.redisClient.GetCartItems(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items: %w", err)
	}

	if items == nil {
		return nil, fmt.Errorf("cart not found")
	}

	found := false
	for i, item := range items {
		if item["product_id"] == productID {
			items[i]["quantity"] = quantity
			items[i]["subtotal"] = float64(quantity) * item["unit_price"].(float64)
			items[i]["updated_at"] = time.Now().Unix()
			found = true
			break
		}
	}

	if !found {
		return nil, fmt.Errorf("item not found in cart")
	}

	if err := s.saveCartToRedis(ctx, userID, items); err != nil {
		return nil, fmt.Errorf("failed to save cart: %w", err)
	}

	return s.mapToCartItem(items[0], userID), nil
}

func (s *Service) RemoveItem(ctx context.Context, userID, productID string) error {
	items, err := s.redisClient.GetCartItems(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get cart items: %w", err)
	}

	if items == nil {
		return fmt.Errorf("cart not found")
	}

	filtered := make([]map[string]interface{}, 0, len(items))
	found := false
	for _, item := range items {
		if item["product_id"] == productID {
			found = true
			continue
		}
		filtered = append(filtered, item)
	}

	if !found {
		return fmt.Errorf("item not found in cart")
	}

	if err := s.saveCartToRedis(ctx, userID, filtered); err != nil {
		return fmt.Errorf("failed to save cart: %w", err)
	}

	return nil
}

func (s *Service) ClearCart(ctx context.Context, userID string) error {
	if err := s.redisClient.DeleteCart(ctx, userID); err != nil {
		return fmt.Errorf("failed to clear cart: %w", err)
	}
	return nil
}

func (s *Service) SaveForLater(ctx context.Context, userID, productID string) (*pb.SavedItem, error) {
	items, err := s.redisClient.GetCartItems(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items: %w", err)
	}

	if items == nil {
		return nil, fmt.Errorf("cart not found")
	}

	found := false
	var savedItem map[string]interface{}
	for i, item := range items {
		if item["product_id"] == productID {
			found = true
			savedItem = item
			savedItem["saved_at"] = time.Now().Unix()
			savedItem["status"] = "saved"
			items = append(items[:i], items[i+1:]...)
			break
		}
	}

	if !found {
		return nil, fmt.Errorf("item not found in cart")
	}

	if err := s.saveCartToRedis(ctx, userID, items); err != nil {
		return nil, fmt.Errorf("failed to save cart: %w", err)
	}

	if err := s.redisClient.SaveForLater(ctx, userID, productID, savedItem); err != nil {
		return nil, fmt.Errorf("failed to save for later: %w", err)
	}

	return s.mapToSavedItem(savedItem, userID), nil
}

func (s *Service) MoveToCart(ctx context.Context, userID, productID string) (*pb.CartItem, error) {
	if err := s.redisClient.MoveToCart(ctx, userID, productID); err != nil {
		return nil, fmt.Errorf("failed to move to cart: %w", err)
	}

	items, err := s.redisClient.GetCartItems(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items: %w", err)
	}

	for _, item := range items {
		if item["product_id"] == productID {
			return s.mapToCartItem(item, userID), nil
		}
	}

	return nil, fmt.Errorf("item not found in cart after move")
}

func (s *Service) saveCartToRedis(ctx context.Context, userID string, items []map[string]interface{}) error {
	totalItems := 0
	totalPrice := 0.0

	for _, item := range items {
		totalItems += int(item["quantity"].(float64))
		totalPrice += item["subtotal"].(float64)
	}

	return s.redisClient.SaveCart(ctx, userID, items, totalItems, totalPrice)
}

func (s *Service) enrichCartItems(ctx context.Context, userID string, items []map[string]interface{}) ([]*pb.CartItem, error) {
	result := make([]*pb.CartItem, 0, len(items))
	productIDs := make([]string, 0, len(items))

	for _, item := range items {
		productIDs = append(productIDs, item["product_id"].(string))
	}

	products, err := s.catalogClient.GetProducts(ctx, productIDs)
	if err != nil {
		products = nil
	}

	productMap := make(map[string]*pb.ProductDetail)
	if products != nil {
		for _, p := range products {
			productMap[p.Id] = p
		}
	}

	for _, item := range items {
		cartItem := s.mapToCartItem(item, userID)

		if productID, ok := item["product_id"].(string); ok {
			if product, exists := productMap[productID]; exists {
				cartItem.ProductName = product.Name
				cartItem.ProductSku = product.Sku
				cartItem.ProductImageUrl = product.ImageUrls
				cartItem.UnitPrice = product.Price
				cartItem.Subtotal = float64(cartItem.Quantity) * product.Price
			}
		}

		result = append(result, cartItem)
	}

	return result, nil
}

func (s *Service) mapToCartItem(item map[string]interface{}, userID string) *pb.CartItem {
	quantity := int32(0)
	if q, ok := item["quantity"]; ok {
		switch v := q.(type) {
		case float64:
			quantity = int32(v)
		case int:
			quantity = int32(v)
		}
	}

	subtotal := 0.0
	if s, ok := item["subtotal"]; ok {
		switch v := s.(type) {
		case float64:
			subtotal = v
		}
	}

	var imageURL string
	if imgs, ok := item["product_image_url"]; ok {
		switch v := imgs.(type) {
		case string:
			imageURL = v
		case []string:
			if len(v) > 0 {
				imageURL = v[0]
			}
		case []interface{}:
			if len(v) > 0 {
				if str, ok := v[0].(string); ok {
					imageURL = str
				}
			}
		}
	}

	return &pb.CartItem{
		Id:             fmt.Sprintf("%v", item["id"]),
		UserId:         userID,
		ProductId:      fmt.Sprintf("%v", item["product_id"]),
		ProductName:    fmt.Sprintf("%v", item["product_name"]),
		ProductSku:     fmt.Sprintf("%v", item["product_sku"]),
		ProductImageUrl: imageURL,
		UnitPrice:      toFloat64(item["unit_price"]),
		Quantity:       quantity,
		Subtotal:       subtotal,
		Status:         fmt.Sprintf("%v", item["status"]),
		CreatedAt:      &pb.Timestamp{Seconds: int64(toFloat64(item["created_at"]))},
		UpdatedAt:      &pb.Timestamp{Seconds: int64(toFloat64(item["updated_at"]))},
	}
}

func (s *Service) mapToSavedItem(item map[string]interface{}, userID string) *pb.SavedItem {
	quantity := int32(0)
	if q, ok := item["quantity"]; ok {
		switch v := q.(type) {
		case float64:
			quantity = int32(v)
		case int:
			quantity = int32(v)
		}
	}

	return &pb.SavedItem{
		Id:          fmt.Sprintf("%v", item["id"]),
		UserId:      userID,
		ProductId:   fmt.Sprintf("%v", item["product_id"]),
		ProductName: fmt.Sprintf("%v", item["product_name"]),
		ProductSku:  fmt.Sprintf("%v", item["product_sku"]),
		UnitPrice:   toFloat64(item["unit_price"]),
		Quantity:    quantity,
		Status:      fmt.Sprintf("%v", item["status"]),
		SavedAt:     &pb.Timestamp{Seconds: int64(toFloat64(item["saved_at"]))},
		CreatedAt:   &pb.Timestamp{Seconds: int64(toFloat64(item["created_at"]))},
	}
}

func toFloat64(v interface{}) float64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return val
	case int:
		return float64(val)
	case int32:
		return float64(val)
	case int64:
		return float64(val)
	case string:
		return 0
	default:
		return 0
	}
}
