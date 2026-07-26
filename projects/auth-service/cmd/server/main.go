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

	"auth-service/internal/config"
	"auth-service/internal/handler"
	"auth-service/internal/middleware"
	"auth-service/internal/model"
	"auth-service/internal/repository"
	"auth-service/internal/service"
	"auth-service/internal/token"
	"auth-service/proto/gen/auth/v1"

	"gorm.io/driver/postgres"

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

	// Initialize PostgreSQL
	dbPool, err := initDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbPool.Close()

	gormDB, err := initGorm(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize GORM: %v", err)
	}

	// Run migrations
	if err := runMigrations(gormDB); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		slog.Warn("Redis connection failed, continuing without cache", "error", err)
	}
	defer redisClient.Close()

	// Initialize JWT provider
	accessExp := time.Duration(cfg.AccessExpiration) * time.Second
	refreshExp := time.Duration(cfg.RefreshExpiration) * time.Second
	jwtProvider := token.NewJWTProvider(
		cfg.AccessSecret,
		cfg.RefreshSecret,
		accessExp,
		refreshExp,
	)

	// Initialize repositories
	userRepo := repository.NewUserRepository(gormDB)
	refreshTokenRepo := repository.NewRefreshTokenRepository(redisClient)

	// Initialize auth service
	authService := service.NewAuthService(userRepo, refreshTokenRepo, jwtProvider, cfg)

	// Initialize auth handler (gRPC server)
	authHandler := handler.NewAuthServiceServer(authService)

	// Initialize auth middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Initialize rate limiter
	rateLimiter := middleware.NewRateLimitMiddleware()

	// Create gRPC server with interceptors
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(
			grpc.ChainUnaryInterceptor(
				authMiddleware.AuthRequired,
				rateLimiter.RateLimit,
				grpcLoggerInterceptor,
			),
		),
	)

	// Register auth service
	authv1.RegisterAuthServiceServer(grpcServer, authHandler)

	// Register health service
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Start gRPC server
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		log.Fatalf("Failed to listen on port %d: %v", cfg.GRPCPort, err)
	}

	slog.Info("Starting Auth Service", "grpc_port", cfg.GRPCPort, "db_host", cfg.DatabaseHost, "db_name", cfg.DatabaseName, "redis_host", cfg.RedisHost, "redis_port", cfg.RedisPort)

	// Handle graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		slog.Info("Shutting down servers...")
		cancel()

		// Graceful shutdown of gRPC
		grpcServer.GracefulStop()
		slog.Info("gRPC server stopped")
	}()

	slog.Info("Auth Service is running", "port", cfg.GRPCPort)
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

	slog.Info("Connected to PostgreSQL", "host", cfg.DatabaseHost, "port", cfg.DatabasePort, "dbname", cfg.DatabaseName)

	return pool, nil
}

func initGorm(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s sslrootcert=%s sslcert=%s sslkey=%s connect_timeout=10",
		cfg.DatabaseHost,
		cfg.DatabasePort,
		cfg.DatabaseUser,
		cfg.DatabasePassword,
		cfg.DatabaseName,
		cfg.DatabaseSSLMode,
		"", "", "",
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	slog.Info("GORM connected to PostgreSQL", "host", cfg.DatabaseHost, "dbname", cfg.DatabaseName)

	return db, nil
}

func runMigrations(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.User{},
		&model.PasswordReset{},
	); err != nil {
		return fmt.Errorf("auto migration failed: %w", err)
	}

	// Create indexes
	db.Exec("CREATE INDEX IF NOT EXISTS idx_users_email ON users(email)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_users_is_active ON users(is_active)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_password_resets_token ON password_resets(token)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_password_resets_user_id ON password_resets(user_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_password_resets_expires_at ON password_resets(expires_at)")

	slog.Info("Database migrations completed")

	return nil
}

func grpcLoggerInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()
	slog.Info("gRPC request started", "method", info.FullMethod)

	resp, err := handler(ctx, req)

	duration := time.Since(start)
	if err != nil {
		slog.Error("gRPC request failed", "method", info.FullMethod, "duration", duration, "error", err)
	} else {
		slog.Info("gRPC request completed", "method", info.FullMethod, "duration", duration)
	}

	return resp, err
}
