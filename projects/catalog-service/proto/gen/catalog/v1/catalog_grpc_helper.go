package catalogv1

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func RegisterCatalogServiceServer(s *grpc.Server, srv CatalogServiceServer) error {
	RegisterCatalogServiceServer(s, srv)
	return nil
}

func StartGRPCServer(port int, srv CatalogServiceServer) error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %w", port, err)
	}

	grpcServer := grpc.NewServer()

	if err := RegisterCatalogServiceServer(grpcServer, srv); err != nil {
		return fmt.Errorf("failed to register service: %w", err)
	}

	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	reflection.Register(grpcServer)

	return grpcServer.Serve(lis)
}
