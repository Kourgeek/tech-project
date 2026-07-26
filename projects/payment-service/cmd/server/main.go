package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"payment-service/internal/config"
	"payment-service/internal/database"
	"payment-service/internal/handler"
	"payment-service/internal/kafka/consumer"
	"payment-service/internal/kafka/producer"
	"payment-service/internal/repository"
	"payment-service/internal/stripe_client"
	paymentv1 "projects/payment-service/proto/gen/payment/v1"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"gorm.io/gorm"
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

	dbPool, err := initDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbPool.Close()

	gormDB, err := database.InitGorm(cfg.GetDSN())
	if err != nil {
		log.Fatalf("Failed to initialize GORM: %v", err)
	}

	if err := runMigrations(gormDB); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	stripeClient := stripe_client.New(cfg.StripeSecretKey, cfg.StripeWebhookSecret)
	yoomoneyClient := stripe_client.NewYooMoney(cfg.YoomoneyShopID, cfg.YoomoneyToken)

	kafkaProducer := producer.NewProducer(cfg.KafkaBrokers, cfg.KafkaTopic)
	kafkaProducer.Start()
	defer kafkaProducer.Stop()

	paymentRepo := repository.NewPaymentRepository(gormDB)
	methodRepo := repository.NewPaymentMethodRepository(gormDB)
	refundRepo := repository.NewRefundRepository(gormDB)

	paymentHandler := handler.NewPaymentHandler(cfg, paymentRepo, methodRepo, refundRepo, stripeClient, yoomoneyClient, kafkaProducer)

	grpcServer := grpc.NewServer()
	paymentv1.RegisterPaymentServiceServer(grpcServer, paymentHandler)

	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	reflection.Register(grpcServer)

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: paymentHandler,
	}

	go func() {
		slog.Info("Starting HTTP server", "port", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		log.Fatalf("Failed to listen on port %d: %v", cfg.GRPCPort, err)
	}

	slog.Info("Starting gRPC server", "port", cfg.GRPCPort)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	kafkaConsumer := consumer.NewConsumer(
		cfg.KafkaBrokers,
		cfg.KafkaTopic,
		"payment-service-group",
		func(ctx context.Context, msg *kafka.Message) error {
			var raw map[string]interface{}
			if err := json.Unmarshal(msg.Value, &raw); err != nil {
				return err
			}

			if payload, ok := raw["payload"].(map[string]interface{}); ok {
				eventType := raw["event_type"].(string)

				if eventType == "order.confirmed" {
					event, err := consumer.ParseOrderConfirmedEvent(msg.Value)
					if err != nil {
						slog.Error("Failed to parse order confirmed event", "error", err)
						return nil
					}
					return paymentHandler.HandleOrderConfirmed(ctx, event)
				}
			}
			return nil
		},
	)

	go func() {
		if err := kafkaConsumer.Start(ctx); err != nil {
			slog.Error("Kafka consumer failed", "error", err)
		}
	}()

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		slog.Info("Shutting down servers...")
		cancel()
		httpServer.Shutdown(context.Background())
		grpcServer.GracefulStop()
		kafkaConsumer.Stop()
		slog.Info("All servers stopped")
	}()

	if err := grpcServer.Serve(lis); err != nil {
		slog.Error("gRPC server failed", "error", err)
	}
}

func initDB(cfg *config.Config) (*pgxpool.Pool, error) {
	dsn := cfg.GetDSN()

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
	if err := database.Migrate(db); err != nil {
		return fmt.Errorf("auto migration failed: %w", err)
	}
	slog.Info("Database migrations completed")
	return nil
}
