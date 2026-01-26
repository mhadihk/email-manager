package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"email-manager/internal/middleware"
	pb "email-manager/proto/email"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// Server wraps the gRPC server
type Server struct {
	grpcServer   *grpc.Server
	port         int
	emailService pb.EmailServiceServer
	logger       *slog.Logger
}

// NewServer creates a new gRPC server with interceptors
func NewServer(port int, emailService pb.EmailServiceServer, logger *slog.Logger) *Server {
	// Create server with unary interceptors
	// Order matters: logging first, then error handling
	unaryInterceptors := []grpc.UnaryServerInterceptor{
		middleware.LoggingInterceptor(logger),
		middleware.ErrorInterceptor(logger),
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(unaryInterceptors...),
	)

	return &Server{
		port:         port,
		emailService: emailService,
		grpcServer:   grpcServer,
		logger:       logger,
	}
}

// Start starts the gRPC server
func (s *Server) Start() error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		s.logger.Error("Failed to listen", "port", s.port, "error", err)
		return fmt.Errorf("failed to listen: %w", err)
	}

	// Register email service
	pb.RegisterEmailServiceServer(s.grpcServer, s.emailService)

	// Register reflection service
	reflection.Register(s.grpcServer)

	s.logger.Info("gRPC server listening", "port", s.port, "address", lis.Addr().String())

	if err := s.grpcServer.Serve(lis); err != nil {
		s.logger.Error("Server.Serve() error", "error", err)
		return fmt.Errorf("failed to serve: %w", err)
	}

	return nil
}

// Stop gracefully stops the gRPC server
func (s *Server) Stop() {
	s.logger.Info("Shutting down gRPC server")
	s.grpcServer.GracefulStop()
	s.logger.Info("gRPC server stopped")
}

// Shutdown handles graceful shutdown
func (s *Server) Shutdown(ctx context.Context) error {
	done := make(chan error, 1)
	go func() {
		s.Stop()
		done <- nil
	}()

	select {
	case <-ctx.Done():
		s.grpcServer.Stop()
		return ctx.Err()
	case err := <-done:
		return err
	}
}
