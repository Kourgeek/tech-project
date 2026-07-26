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
	"time"

	searchv1 "projects/search-service/proto/gen/search/v1"
	"search-service/internal/config"
	"search-service/internal/es_client"
	"search-service/internal/handler"
	"search-service/internal/indexer"
	"search-service/internal/search"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	slog.SetDefault(slog.New(
		&slog.JSONHandler{
			Level: cfg.LogLevel,
		},
		&slog.HandlerOptions{
			Level: cfg.LogLevel,
		},
	))

	// Initialize Elasticsearch client
	esClient, err := es_client.New(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Elasticsearch client: %v", err)
	}

	// Create index if not exists
	ctx := context.Background()
	if err := esClient.CreateIndex(ctx); err != nil {
		slog.Warn("Failed to create index (may already exist)", "error", err)
	}

	// Initialize searcher and indexer
	searcher := search.NewSearcher(esClient)
	indexer := indexer.NewIndexer(searcher, esClient)

	// Initialize handler
	searchHandler := handler.NewSearchHandler(searcher, indexer, esClient)

	// Create gRPC server with interceptors
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			loggingInterceptor,
			recoveryInterceptor,
		),
	)

	// Register service
	searchv1.RegisterSearchServiceServer(grpcServer, searchHandler)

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

	slog.Info("Starting Search Service", "grpc_port", cfg.GRPCPort)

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

// loggingInterceptor logs gRPC requests and responses.
func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()
	slog.Info("gRPC request started", "method", info.FullMethod)

	resp, err := handler(ctx, req)
	duration := time.Since(start)

	if err != nil {
		slog.Error("gRPC request failed", "method", info.FullMethod, "duration_ms", duration.Milliseconds(), "error", err)
	} else {
		slog.Info("gRPC request completed", "method", info.FullMethod, "duration_ms", duration.Milliseconds())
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
