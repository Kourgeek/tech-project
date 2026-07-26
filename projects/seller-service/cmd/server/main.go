package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"seller-service/internal/config"
	"seller-service/internal/handler"
	"seller-service/internal/catalog_client"
	"seller-service/internal/order_client"
	"seller-service/internal/repository"
	"seller-service/internal/service"
	pb "seller-service/proto/gen/seller/v1"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Println("=== Seller Service Starting ===")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	log.Printf("Configuration loaded: env=%s, db=%s:%d/%s", cfg.Env, cfg.DBHost, cfg.DBPort, cfg.DBName)

	// Connect to PostgreSQL
	pool, err := connectDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()
	log.Println("Connected to PostgreSQL")

	// Run migrations
	if err := runMigrations(pool); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("Database migrations completed")

	// Initialize repositories
	sellerRepo := repository.NewSellerRepository(pool)
	accountRepo := repository.NewSellerAccountRepository(pool)
	documentRepo := repository.NewSellerDocumentRepository(pool)
	log.Println("Repositories initialized")

	// Initialize external clients
	catalogClient := catalog_client.NewCatalogClient(cfg.CatalogHost, cfg.CatalogPort)
	orderClient := order_client.NewOrderClient(cfg.OrderHost, cfg.OrderPort)
	log.Println("External clients initialized")

	// Initialize service
	sellerService := service.NewSellerService(sellerRepo, accountRepo, documentRepo, catalogClient, orderClient)
	log.Println("Seller service initialized")

	// Initialize gRPC handler
	sellerHandler := handler.NewSellerHandler(sellerService)
	log.Println("gRPC handler initialized")

	// Start gRPC server
	grpcServer := startGRPCServer(sellerHandler, cfg.GRPCPort)
	log.Printf("gRPC server listening on :%d", cfg.GRPCPort)

	// Start HTTP health check server
	httpServer := startHealthServer(cfg.HTTPPort)
	log.Printf("Health check server listening on :%d", cfg.HTTPPort)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	log.Println("Seller service is running. Press Ctrl+C to stop.")
	<-quit

	log.Println("Shutting down Seller Service...")

	// Shutdown gRPC server
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	grpcServer.GracefulStop()
	log.Println("gRPC server stopped")

	// Shutdown HTTP server
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	httpServer.Shutdown(ctx2)
	log.Println("HTTP server stopped")

	log.Println("Seller Service shutdown complete")
}

func connectDB(cfg *config.Config) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}

func runMigrations(pool *pgxpool.Pool) error {
	migrations := []string{
		// Sellers table
		`CREATE TABLE IF NOT EXISTS sellers (
			id UUID PRIMARY KEY,
			user_id VARCHAR(255) NOT NULL UNIQUE,
			business_name VARCHAR(255) NOT NULL,
			business_description TEXT,
			tax_id VARCHAR(100),
			logo_url TEXT,
			status VARCHAR(50) NOT NULL DEFAULT 'pending',
			rating DOUBLE PRECISION NOT NULL DEFAULT 0,
			total_ratings INTEGER NOT NULL DEFAULT 0,
			total_sales BIGINT NOT NULL DEFAULT 0,
			total_products BIGINT NOT NULL DEFAULT 0,
			verification_doc_url TEXT,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_sellers_user_id ON sellers(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_sellers_status ON sellers(status)`,

		// Seller Accounts table
		`CREATE TABLE IF NOT EXISTS seller_accounts (
			id UUID PRIMARY KEY,
			seller_id UUID NOT NULL REFERENCES sellers(id) ON DELETE CASCADE,
			bank_name VARCHAR(255) NOT NULL,
			account_number VARCHAR(255) NOT NULL,
			routing_number VARCHAR(100),
			account_holder_name VARCHAR(255),
			status VARCHAR(50) NOT NULL DEFAULT 'pending',
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_seller_accounts_seller_id ON seller_accounts(seller_id)`,
		`CREATE INDEX IF NOT EXISTS idx_seller_accounts_status ON seller_accounts(status)`,

		// Seller Documents table
		`CREATE TABLE IF NOT EXISTS seller_documents (
			id UUID PRIMARY KEY,
			seller_id UUID NOT NULL REFERENCES sellers(id) ON DELETE CASCADE,
			type VARCHAR(100) NOT NULL,
			file_url TEXT NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'pending',
			verification_notes TEXT,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_seller_documents_seller_id ON seller_documents(seller_id)`,
		`CREATE INDEX IF NOT EXISTS idx_seller_documents_type ON seller_documents(type)`,
		`CREATE INDEX IF NOT EXISTS idx_seller_documents_status ON seller_documents(status)`,
	}

	for _, migration := range migrations {
		if _, err := pool.Exec(context.Background(), migration); err != nil {
			return fmt.Errorf("failed to execute migration: %w", err)
		}
	}

	return nil
}

func startGRPCServer(handler *handler.SellerHandler, port int) *grpc.Server {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("Failed to listen on port %d: %v", port, err)
	}

	server := grpc.NewServer()
	pb.RegisterSellerServiceServer(server, handler)

	// Enable reflection for debugging
	reflection.Register(server)

	go func() {
		if err := server.Serve(lis); err != nil {
			log.Fatalf("Failed to start gRPC server: %v", err)
		}
	}()

	return server
}

func startHealthServer(port int) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","service":"seller-service"}`))
	})
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ready"}`))
	})

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start health server: %v", err)
		}
	}()

	return server
}
