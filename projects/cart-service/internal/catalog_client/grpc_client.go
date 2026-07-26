package catalog_client

import (
	"context"
	"fmt"
	"time"

	pb "cart-service/proto/gen/cart/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// GrpcClient implements CatalogClient via gRPC.
// It provides a placeholder for catalog service gRPC communication.
type GrpcClient struct {
	conn    *grpc.ClientConn
	timeout time.Duration
}

// NewGrpcClient creates a new gRPC catalog client.
func NewGrpcClient(addr string) (*GrpcClient, error) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial catalog service: %w", err)
	}
	return &GrpcClient{conn: conn, timeout: 5 * time.Second}, nil
}

// Close closes the gRPC connection.
func (c *GrpcClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// GetProduct fetches a single product from the catalog service via gRPC.
// Note: This is a placeholder. In production, import catalogv1 proto
// and use the generated CatalogServiceClient.
func (c *GrpcClient) GetProduct(ctx context.Context, productID string) (*pb.ProductDetail, error) {
	_ = ctx
	_ = productID
	// TODO: Implement gRPC call to catalog service
	// Import: catalogv1 "catalog-service/proto/gen/catalog/v1"
	// client := catalogv1.NewCatalogServiceClient(c.conn)
	// resp, err := client.GetProduct(ctx, &catalogv1.GetProductRequest{Id: productID})
	// if err != nil {
	//     return nil, err
	// }
	// return &pb.ProductDetail{
	//     Id:             resp.Id,
	//     Name:           resp.Name,
	//     Sku:            resp.Sku,
	//     Description:    resp.Description,
	//     Price:          resp.Price,
	//     CompareAtPrice: resp.CompareAtPrice,
	//     CategoryId:     resp.CategoryId,
	//     BrandId:        resp.BrandId,
	//     Status:         resp.Status,
	//     IsActive:       resp.IsActive,
	//     ImageUrls:      resp.ImageUrls,
	// }, nil
	return nil, fmt.Errorf("gRPC catalog client not implemented - use HTTP fallback")
}

// GetProducts fetches multiple products from the catalog service via gRPC.
func (c *GrpcClient) GetProducts(ctx context.Context, productIDs []string) ([]*pb.ProductDetail, error) {
	_ = ctx
	_ = productIDs
	// TODO: Implement batch gRPC call
	return nil, nil
}

// MockCatalogClient implements CatalogClient for testing.
type MockCatalogClient struct {
	Products map[string]*pb.ProductDetail
}

// NewMockCatalogClient creates a new mock catalog client.
func NewMockCatalogClient() *MockCatalogClient {
	return &MockCatalogClient{
		Products: make(map[string]*pb.ProductDetail),
	}
}

// AddProduct adds a product to the mock catalog.
func (m *MockCatalogClient) AddProduct(product *pb.ProductDetail) {
	m.Products[product.Id] = product
}

// GetProduct returns a product from the mock catalog.
func (m *MockCatalogClient) GetProduct(ctx context.Context, productID string) (*pb.ProductDetail, error) {
	_ = ctx
	if product, ok := m.Products[productID]; ok {
		return product, nil
	}
	return nil, fmt.Errorf("product not found: %s", productID)
}

// GetProducts returns multiple products from the mock catalog.
func (m *MockCatalogClient) GetProducts(ctx context.Context, productIDs []string) ([]*pb.ProductDetail, error) {
	_ = ctx
	var products []*pb.ProductDetail
	for _, id := range productIDs {
		if product, ok := m.Products[id]; ok {
			products = append(products, product)
		}
	}
	return products, nil
}
