package cartv1

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"cart-service/internal/cart"
	"cart-service/internal/config"
	"cart-service/internal/redis_client"
	"cart-service/internal/catalog_client"

	pb "cart-service/proto/gen/cart/v1"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		return
	}

	slog.Info("Starting Cart Service", "config", cfg)

	ctx := context.Background()

	// Initialize Redis
	redisClient := redis_client.New(ctx, cfg.RedisAddr(), cfg.RedisPassword, cfg.RedisDB, cfg.CartTTL, cfg.SavedTTL)
	if err := redisClient.Ping(ctx).Err(); err != nil {
		slog.Warn("Redis connection failed, continuing without cache", "error", err)
	}
	defer redisClient.Close()

	// Initialize Catalog Service client
	catalogClient, err := catalog_client.NewGrpcClient(cfg.CatalogServiceAddr())
	if err != nil {
		slog.Warn("Failed to connect to catalog service", "error", err, "addr", cfg.CatalogServiceAddr())
	}
	defer func() {
		if catalogClient != nil {
			catalogClient.Close()
		}
	}()

	// Initialize Cart Service
	cartService := cart.New(
		redisClient,
		catalogClient,
		cfg.CartTTL,
		cfg.SavedTTL,
	)

	// Initialize gRPC handler
	cartHandler := cart.NewCartHandler(cartService)

	// Create gRPC server
	grpcServer := grpc.NewServer()
	pb.RegisterCartServiceServer(grpcServer, cartHandler)

	// Register health service
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Start gRPC server
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		slog.Error("Failed to listen", "port", cfg.GRPCPort, "error", err)
		return
	}

	slog.Info("gRPC server listening", "port", cfg.GRPCPort)
	if err := grpcServer.Serve(lis); err != nil {
		slog.Error("gRPC server stopped", "error", err)
	}
}
