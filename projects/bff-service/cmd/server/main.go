package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bff-service/internal/cache"
	"bff-service/internal/client"
	"bff-service/internal/config"
	"bff-service/internal/handler"
	"bff-service/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	slog.SetDefault(slog.New(
		&slog.JSONHandler{
			Level: config.ParseLogLevel(cfg.Log.Level),
		},
		&slog.HandlerOptions{
			Level: config.ParseLogLevel(cfg.Log.Level),
		},
	))

	ctx := context.Background()

	// Initialize Redis cache
	redisAddr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	if err := redisClient.Ping(ctx).Err(); err != nil {
		slog.Warn("Redis not available, cache will be skipped", "error", err)
	} else {
		slog.Info("Connected to Redis", "addr", redisAddr)
	}

	redisCache, err := cache.NewCache(ctx, redisAddr, cfg.Redis.Password, cfg.Redis.DB, cfg.Redis.Prefix)
	if err != nil {
		slog.Warn("Failed to initialize cache", "error", err)
		redisCache = nil
	}
	defer func() {
		if redisCache != nil {
			redisCache.Close()
		}
		redisClient.Close()
	}()

	// Initialize gRPC clients
	svcClients, err := client.NewGRPCClient(ctx, cfg.Services)
	if err != nil {
		slog.Error("Failed to initialize gRPC clients", "error", err)
		os.Exit(1)
	}
	defer svcClients.Close()

	// Initialize handlers with dependencies
	productHandler := handler.NewProductHandler()
	authHandler := handler.NewAuthHandler()
	cartHandler := handler.NewCartHandler()
	orderHandler := handler.NewOrderHandler()
	userHandler := handler.NewUserHandler()
	sellerHandler := handler.NewSellerHandler()
	notificationHandler := handler.NewNotificationHandler()

	// Set up Gin router
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	// Middleware chain
	router.Use(middleware.RequestID())
	router.Use(middleware.RequestLogger())
	router.Use(middleware.CORS(middleware.DefaultCORSConfig()))

	rateLimiter := middleware.NewRateLimiter(cfg.RateLimit.RPS, cfg.RateLimit.Burst, cfg.RateLimit.SkipPaths)
	router.Use(rateLimiter.RateLimit())

	// Health check endpoints (no auth)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})
	router.GET("/ready", func(c *gin.Context) {
		if redisClient.Ping(ctx).Err() != nil {
			c.JSON(503, gin.H{"status": "not_ready", "redis": "disconnected"})
			return
		}
		c.JSON(200, gin.H{"status": "ready"})
	})

	// Public auth routes (no auth required)
	authGroup := router.Group("/api/v1/auth")
	{
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/register", authHandler.Register)
	}

	// Public product routes (no auth for browsing)
	productsGroup := router.Group("/api/v1/products")
	{
		productsGroup.GET("", productHandler.GetProducts)
		productsGroup.GET("/:id", productHandler.GetProductDetails)
	}

	// Seller routes (no auth for browsing)
	sellersGroup := router.Group("/api/v1/sellers")
	{
		sellersGroup.GET("/:id", sellerHandler.GetSeller)
	}

	// Notification routes (no auth for browsing)
	notificationsGroup := router.Group("/api/v1/notifications")
	{
		notificationsGroup.GET("", notificationHandler.GetNotifications)
	}

	// Protected routes (JWT required)
	protected := router.Group("/api/v1")
	protected.Use(middleware.JWTAuth(middleware.DefaultJWTConfig()))
	{
		// Cart
		cart := protected.Group("/cart")
		{
			cart.GET("", cartHandler.GetCart)
			cart.POST("/items", cartHandler.AddItem)
		}

		// Orders
		orders := protected.Group("/orders")
		{
			orders.POST("", orderHandler.Checkout)
			orders.GET("", orderHandler.GetOrders)
		}

		// Checkout status
		protected.GET("/checkout/:orderId/status", orderHandler.GetOrderStatus)

		// User
		protected.GET("/users/me", userHandler.GetMe)
	}

	// Create HTTP server
	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		slog.Info("Starting BFF Service", "port", cfg.Server.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down BFF Service...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("HTTP server shutdown failed", "error", err)
	}

	slog.Info("BFF Service stopped")
}
