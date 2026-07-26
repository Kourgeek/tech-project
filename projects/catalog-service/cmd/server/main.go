package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"catalog-service/internal/config"
	"catalog-service/internal/database"
	"catalog-service/internal/handler"
	"catalog-service/internal/repository"
	"catalog-service/internal/router"
	"catalog-service/internal/service"
	"catalog-service/proto/gen/catalog/v1"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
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
			Level: cfg.LogLevel,
		},
		&slog.HandlerOptions{
			Level: cfg.LogLevel,
		},
	))

	// Initialize database
	dbPool, err := initDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbPool.Close()

	gormDB, err := database.InitGorm(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize GORM: %v", err)
	}

	// Run migrations
	if err := runMigrations(gormDB); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.DatabaseHost, 6379),
		Password: "",
		DB:       0,
	})
	if err := redisClient.Ping(context.Background()).Error(); err != nil {
		slog.Warn("Redis connection failed, continuing without cache", "error", err)
	}
	defer redisClient.Close()

	// Initialize repositories
	categoryRepo := repository.NewCategoryRepository(gormDB)
	brandRepo := repository.NewBrandRepository(gormDB)
	productRepo := repository.NewProductRepository(gormDB)

	// Initialize services
	categoryService := service.NewCategoryService(categoryRepo)
	brandService := service.NewBrandService(brandRepo)
	productService := service.NewProductService(productRepo)

	// Initialize handlers
	categoryHandler := handler.NewCategoryHandler(categoryService)
	brandHandler := handler.NewBrandHandler(brandService)
	productHandler := handler.NewProductHandler(productService)

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Register services
	catalogv1.RegisterCatalogServiceServer(grpcServer,
		grpc.ChainUnaryInterceptor(
			grpcMiddleware(categoryHandler),
			grpcMiddleware(brandHandler),
			grpcMiddleware(productHandler),
		),
	)

	// Register health service
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Start HTTP server (REST API)
	httpRouter := router.NewRouter(gormDB, nil)
	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", 8080),
		Handler: httpRouter,
	}

	go func() {
		slog.Info("Starting HTTP server", "port", 8080)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	// Start gRPC server
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		log.Fatalf("Failed to listen on port %d: %v", cfg.GRPCPort, err)
	}

	slog.Info("Starting gRPC server", "port", cfg.GRPCPort)

	// Handle graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		slog.Info("Shutting down servers...")
		cancel()
		httpServer.Shutdown(context.Background())
		grpcServer.GracefulStop()
		slog.Info("All servers stopped")
	}()

	if err := grpcServer.Serve(lis); err != nil {
		slog.Error("gRPC server failed", "error", err)
	}
}

func initDB(cfg *config.Config) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.DatabaseHost,
		cfg.DatabasePort,
		cfg.DatabaseUser,
		cfg.DatabasePassword,
		cfg.DatabaseName,
		cfg.DatabaseSSLMode,
	)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	slog.Info("Connected to database", "host", cfg.DatabaseHost, "port", cfg.DatabasePort, "dbname", cfg.DatabaseName)

	return pool, nil
}

func runMigrations(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&database.Category{},
		&database.Brand{},
		&database.Product{},
		&database.Tag{},
	); err != nil {
		return fmt.Errorf("auto migration failed: %w", err)
	}

	// Create indexes
	db.Exec("CREATE INDEX IF NOT EXISTS idx_categories_path ON categories(path)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_categories_parent ON categories(parent_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_categories_slug ON categories(slug)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_brands_slug ON brands(slug)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_products_sku ON products(sku)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_products_brand ON products(brand_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_products_status ON products(status)")

	return nil
}

func grpcMiddleware(handlers ...interface{}) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		slog.Info("gRPC request", "method", info.FullMethod)
		return handler(ctx, req)
	}
}
