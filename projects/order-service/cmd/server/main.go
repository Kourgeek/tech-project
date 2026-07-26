package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"order-service/internal/catalog_client"
	"order-service/internal/cart_client"
	"order-service/internal/config"
	"order-service/internal/handler"
	"order-service/internal/kafka_publisher"
	"order-service/internal/order"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	orderv1 "projects/order-service/proto/gen/order/v1"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	slog.SetDefault(slog.New(
		&slog.JSONHandler{
			Level: cfg.Log.Level,
		},
		&slog.HandlerOptions{
			Level: cfg.Log.Level,
		},
	))

	// Initialize database connection pool
	pool, err := initDBPool(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database pool: %v", err)
	}
	defer pool.Close()

	// Initialize GORM for migrations
	gormDB, err := initGorm(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize GORM: %v", err)
	}

	// Run migrations
	if err := runMigrations(gormDB); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	orderRepo := order.NewOrderRepository(pool)

	// Initialize Kafka publisher
	kafkaPublisher := kafka_publisher.NewKafkaPublisher(
		cfg.Kafka.Brokers,
		cfg.Kafka.OrderCreatedTopic,
		cfg.Kafka.OrderStatusChangedTopic,
		cfg.Kafka.MaxRetries,
	)
	defer kafkaPublisher.Close()

	// Initialize gRPC clients for external services
	cartClient := cart_client.NewCartClient(cfg.Cart.Host, cfg.Cart.Port)
	catalogClient := catalog_client.NewCatalogClient(cfg.Catalog.Host, cfg.Catalog.Port)

	// Initialize order service
	orderSvc := order.NewOrderService(orderRepo, kafkaPublisher, cartClient, catalogClient)

	// Initialize handler
	orderHandler := handler.NewOrderHandler(orderSvc, kafkaPublisher, cartClient, catalogClient)

	// Create gRPC server with interceptors
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			loggingInterceptor,
			recoveryInterceptor,
		),
	)

	// Register OrderService
	orderv1.RegisterOrderServiceServer(grpcServer, orderHandler)

	// Register health service
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Start gRPC server
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		log.Fatalf("Failed to listen on port %d: %v", cfg.Server.GRPCPort, err)
	}

	slog.Info("Starting Order Service",
		"grpc_port", cfg.Server.GRPCPort,
		"http_port", cfg.Server.HTTPPort,
		"db_host", cfg.DB.Host,
		"db_name", cfg.DB.DBName,
	)

	// Handle graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		slog.Info("Shutting down servers...")
		cancel()

		// Graceful stop
		grpcServer.GracefulStop()
		slog.Info("All servers stopped")
	}()

	if err := grpcServer.Serve(lis); err != nil {
		slog.Error("gRPC server failed", "error", err)
		os.Exit(1)
	}
}

func initDBPool(cfg *config.Config) (*pgxpool.Pool, error) {
	dsn := cfg.DB.DSN()

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	slog.Info("Connected to database",
		"host", cfg.DB.Host,
		"port", cfg.DB.Port,
		"dbname", cfg.DB.DBName,
	)

	return pool, nil
}

func initGorm(cfg *config.Config) (*gorm.DB, error) {
	dsn := cfg.DB.DSN()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return db, nil
}

func runMigrations(db *gorm.DB) error {
	slog.Info("Running database migrations...")

	if err := db.AutoMigrate(
		&order.OrderModel{},
		&order.OrderItemModel{},
		&order.OrderStatusHistoryModel{},
	); err != nil {
		return fmt.Errorf("auto migration failed: %w", err)
	}

	// Create indexes
	indexes := []struct {
		query  string
		name   string
	}{
		{"CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id)", "idx_orders_user_id"},
		{"CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status)", "idx_orders_status"},
		{"CREATE INDEX IF NOT EXISTS idx_orders_user_status ON orders(user_id, status)", "idx_orders_user_status"},
		{"CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id)", "idx_order_items_order_id"},
		{"CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON order_items(product_id)", "idx_order_items_product_id"},
		{"CREATE INDEX IF NOT EXISTS idx_order_status_history_order_id ON order_status_history(order_id)", "idx_order_status_history_order_id"},
		{"CREATE INDEX IF NOT EXISTS idx_order_status_history_changed_at ON order_status_history(changed_at)", "idx_order_status_history_changed_at"},
	}

	for _, idx := range indexes {
		if err := db.Exec(idx.query).Error; err != nil {
			slog.Warn("Failed to create index (may already exist)", "index", idx.name, "error", err)
		}
	}

	slog.Info("Database migrations completed")
	return nil
}

// loggingInterceptor logs gRPC requests and responses.
func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()
	slog.Info("gRPC request started", "method", info.FullMethod)

	resp, err := handler(ctx, req)
	duration := time.Since(start)

	if err != nil {
		slog.Error("gRPC request failed",
			"method", info.FullMethod,
			"duration_ms", duration.Milliseconds(),
			"error", err,
		)
	} else {
		slog.Info("gRPC request completed",
			"method", info.FullMethod,
			"duration_ms", duration.Milliseconds(),
		)
	}

	return resp, err
}

// recoveryInterceptor recovers from panics.
func recoveryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("gRPC panic recovered", "method", info.FullMethod, "panic", r)
		}
	}()

	return handler(ctx, req)
}
