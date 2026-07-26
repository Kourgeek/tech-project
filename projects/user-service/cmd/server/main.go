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

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"google.golang.org/grpc"

	"user-service/internal/config"
	"user-service/internal/model"
	"user-service/internal/redis_cache"
	"user-service/internal/user/repository"
	"user-service/internal/user/service"
	"user-service/internal/user/handler"
	"user-service/internal/address/service"
	"user-service/internal/address/repository"
	"user-service/internal/wishlist/service"
	"user-service/internal/wishlist/repository"

	pb "projects/user-service/proto/gen/user/v1"

	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	})))

	db, err := initDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := migrateDB(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	redisClient := initRedis(cfg)
	defer redisClient.Close(context.Background())

	cache := redis_cache.NewCache(redisClient)

	userRepo := repository.NewUserRepository(db)
	addressRepo := repository.NewAddressRepository(db)
	wishlistRepo := repository.NewWishlistRepository(db)

	userSvc := service.NewUserService(userRepo, cache)
	addressSvc := service.NewAddressService(addressRepo, cache)
	wishlistSvc := service.NewWishlistService(wishlistRepo, cache)

	grpcServer := grpc.NewServer()
	pb.RegisterUserServiceServer(grpcServer, handler.NewUserServiceServer(userSvc, addressSvc, wishlistSvc))

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		log.Fatalf("Failed to listen on port %d: %v", cfg.GRPCPort, err)
	}

	slog.Info("User Service starting", "port", cfg.GRPCPort, "config", cfg.String())

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down user service...")
	grpcServer.GracefulStop()
	slog.Info("User service stopped")
}

func initDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		cfg.DatabaseHost,
		cfg.DatabasePort,
		cfg.DatabaseUser,
		cfg.DatabasePassword,
		cfg.DatabaseName,
		cfg.DatabaseSSLMode,
	)

	return gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
}

func migrateDB(db *gorm.DB) error {
	slog.Info("Running database migrations...")

	if err := db.AutoMigrate(&model.User{}); err != nil {
		return fmt.Errorf("migrate user: %w", err)
	}
	if err := db.AutoMigrate(&model.Address{}); err != nil {
		return fmt.Errorf("migrate address: %w", err)
	}
	if err := db.AutoMigrate(&model.WishlistItem{}); err != nil {
		return fmt.Errorf("migrate wishlist: %w", err)
	}

	slog.Info("Database migrations completed")
	return nil
}

func initRedis(cfg *config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
}
