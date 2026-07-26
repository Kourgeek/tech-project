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

	"notification-service/internal/config"
	"notification-service/internal/email"
	"notification-service/internal/handler"
	"notification-service/internal/kafka_consumer"
	"notification-service/internal/notification"
	"notification-service/internal/push"
	"notification-service/internal/sms"
	"notification-service/internal/template"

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
			Level: cfg.Log.Level,
		},
	))

	// Initialize notification repository
	repo := notification.NewRepository()

	// Initialize template manager
	templateMgr := template.NewManager()

	// Initialize email sender
	var emailSender *email.Sender
	if cfg.SMTP.Username != "" || cfg.SMTP.Password != "" {
		emailSender = email.NewSender(
			cfg.SMTP.Host,
			cfg.SMTP.Port,
			cfg.SMTP.Username,
			cfg.SMTP.Password,
			cfg.SMTP.FromEmail,
			cfg.SMTP.EnableTLS,
		)
	} else {
		emailSender = email.NewStubSender()
	}

	// Initialize push notification sender
	var pushSender *push.Sender
	if cfg.Push.Enabled {
		pushSender = push.NewSender(cfg.Push.Provider, true)
	} else {
		pushSender = push.NewStubSender()
	}

	// Initialize SMS sender
	var smsSender *sms.Sender
	if cfg.SMS.Enabled {
		smsSender = sms.NewSender(
			cfg.SMS.Provider,
			cfg.SMS.AccountSID,
			cfg.SMS.FromNumber,
			true,
		)
	} else {
		smsSender = sms.NewStubSender()
	}

	// Initialize notification service
	notificationSvc := notification.NewService(
		repo,
		emailSender,
		pushSender,
		smsSender,
		templateMgr,
		&kafka_consumer.Topics{
			OrderCreated:       cfg.Kafka.Topics.OrderCreated,
			OrderStatusChanged: cfg.Kafka.Topics.OrderStatusChanged,
			PaymentCompleted:   cfg.Kafka.Topics.PaymentCompleted,
			PaymentFailed:      cfg.Kafka.Topics.PaymentFailed,
		},
	)

	// Initialize gRPC handler
	notificationHandler := handler.NewNotificationHandler(notificationSvc, repo)

	// Initialize Kafka consumer
	kafkaTopics := &kafka_consumer.Topics{
		OrderCreated:       cfg.Kafka.Topics.OrderCreated,
		OrderStatusChanged: cfg.Kafka.Topics.OrderStatusChanged,
		PaymentCompleted:   cfg.Kafka.Topics.PaymentCompleted,
		PaymentFailed:      cfg.Kafka.Topics.PaymentFailed,
	}
	kafkaConsumer := kafka_consumer.NewConsumer(kafkaTopics, notificationSvc)

	// Create gRPC server
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			loggingInterceptor,
			recoveryInterceptor,
		),
	)

	// Register services
	handler.RegisterNotificationService(grpcServer, notificationHandler)

	// Register health service
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	// Enable reflection
	reflection.Register(grpcServer)

	// Start gRPC server
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		log.Fatalf("Failed to listen on port %d: %v", cfg.Server.GRPCPort, err)
	}

	slog.Info("Starting Notification Service",
		"grpc_port", cfg.Server.GRPCPort,
		"db_host", cfg.DB.Host,
		"db_name", cfg.DB.DBName,
		"email_enabled", emailSender.IsEnabled(),
		"push_enabled", pushSender.IsEnabled(),
		"sms_enabled", smsSender.IsEnabled(),
		"templates", fmt.Sprintf("%v", templateMgr.GetTemplateNames()),
	)

	// Start Kafka consumer
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := kafkaConsumer.Start(ctx); err != nil {
		slog.Warn("Failed to start Kafka consumer", "error", err)
	}

	// Handle graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		slog.Info("Shutting down servers...")
		cancel()
		kafkaConsumer.Stop()
		grpcServer.GracefulStop()
		slog.Info("All servers stopped")
	}()

	if err := grpcServer.Serve(lis); err != nil {
		slog.Error("gRPC server failed", "error", err)
		os.Exit(1)
	}
}

func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	slog.Info("gRPC request", "method", info.FullMethod)
	return handler(ctx, req)
}

func recoveryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("gRPC panic recovered", "method", info.FullMethod, "panic", r)
		}
	}()
	return handler(ctx, req)
}
