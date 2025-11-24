// Package grpc provides gRPC server implementation
package grpc

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/vertikon/mcp-workforce-time/internal/interfaces/grpc/interceptors"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

// ServerConfig holds configuration for gRPC server
type ServerConfig struct {
	Port             int             `json:"port"`
	Host             string          `json:"host"`
	MaxRecvMsgSize   int             `json:"max_recv_msg_size"` // in bytes
	MaxSendMsgSize   int             `json:"max_send_msg_size"` // in bytes
	EnableReflection bool            `json:"enable_reflection"`
	EnableAuth       bool            `json:"enable_auth"`
	EnableLogging    bool            `json:"enable_logging"`
	EnableRateLimit  bool            `json:"enable_rate_limit"`
	KeepAlive        KeepAliveConfig `json:"keep_alive"`
}

// KeepAliveConfig holds keepalive configuration
type KeepAliveConfig struct {
	Time                time.Duration `json:"time"`
	Timeout             time.Duration `json:"timeout"`
	PermitWithoutStream bool          `json:"permit_without_stream"`
}

// DefaultServerConfig returns default server configuration
func DefaultServerConfig() *ServerConfig {
	return &ServerConfig{
		Port:             50051,
		Host:             "0.0.0.0",
		MaxRecvMsgSize:   4 * 1024 * 1024, // 4MB
		MaxSendMsgSize:   4 * 1024 * 1024, // 4MB
		EnableReflection: true,
		EnableAuth:       false,
		EnableLogging:    true,
		EnableRateLimit:  true,
		KeepAlive: KeepAliveConfig{
			Time:                30 * time.Second,
			Timeout:             5 * time.Second,
			PermitWithoutStream: true,
		},
	}
}

// Server represents a gRPC server
type Server struct {
	config   *ServerConfig
	server   *grpc.Server
	logger   *zap.Logger
	services []ServiceRegistrar
}

// ServiceRegistrar defines interface for services that can register with gRPC
type ServiceRegistrar interface {
	RegisterService(grpcServer *grpc.Server)
	Name() string
}

// NewServer creates a new gRPC server
func NewServer(config *ServerConfig) *Server {
	if config == nil {
		config = DefaultServerConfig()
	}

	// Build server options
	opts := []grpc.ServerOption{
		grpc.MaxRecvMsgSize(config.MaxRecvMsgSize),
		grpc.MaxSendMsgSize(config.MaxSendMsgSize),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			Time:    config.KeepAlive.Time,
			Timeout: config.KeepAlive.Timeout,
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime: 5 * time.Second,
		}),
	}

	// Add interceptors in order: logging -> metrics -> auth
	// Always add metrics interceptor for observability
	metricsInterceptor := interceptors.NewMetricsInterceptor()
	opts = append(opts, grpc.UnaryInterceptor(metricsInterceptor.Unary()))
	opts = append(opts, grpc.StreamInterceptor(metricsInterceptor.Stream()))

	// Add logging interceptor if enabled
	if config.EnableLogging {
		loggingInterceptor := interceptors.NewLoggingInterceptor()
		opts = append(opts, grpc.UnaryInterceptor(loggingInterceptor.Unary()))
		opts = append(opts, grpc.StreamInterceptor(loggingInterceptor.Stream()))
	}

	// Add auth interceptor if enabled
	if config.EnableAuth {
		// Default: allow empty token list (can be configured via environment)
		allowedTokens := []string{} // Should be loaded from config
		authInterceptor := interceptors.NewAuthInterceptor(true, allowedTokens)
		opts = append(opts, grpc.UnaryInterceptor(authInterceptor.Unary()))
		opts = append(opts, grpc.StreamInterceptor(authInterceptor.Stream()))
	}

	// if config.EnableRateLimit {
	// 	rateLimitInterceptor := interceptors.NewRateLimitInterceptor(rateLimiter, 100, time.Minute)
	// 	opts = append(opts, grpc.UnaryInterceptor(rateLimitInterceptor.Unary()))
	// 	opts = append(opts, grpc.StreamInterceptor(rateLimitInterceptor.Stream()))
	// }

	grpcServer := grpc.NewServer(opts...)

	// Enable reflection if configured
	if config.EnableReflection {
		reflection.Register(grpcServer)
	}

	return &Server{
		config:   config,
		server:   grpcServer,
		logger:   logger.Get(),
		services: []ServiceRegistrar{},
	}
}

// RegisterService registers a service with the gRPC server
func (s *Server) RegisterService(service ServiceRegistrar) {
	service.RegisterService(s.server)
	s.services = append(s.services, service)
	s.logger.Info("gRPC service registered", zap.String("service", service.Name()))
}

// Start starts the gRPC server on the given listener
func (s *Server) Start(lis net.Listener) error {
	s.logger.Info("Starting gRPC server",
		zap.String("address", lis.Addr().String()),
		zap.Int("services", len(s.services)))

	return s.server.Serve(lis)
}

// StartWithContext starts the gRPC server and waits for context cancellation
func (s *Server) StartWithContext(ctx context.Context) error {
	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	s.logger.Info("Starting gRPC server",
		zap.String("address", addr),
		zap.Int("services", len(s.services)))

	// Start server in goroutine
	errChan := make(chan error, 1)
	go func() {
		if err := s.server.Serve(lis); err != nil {
			errChan <- err
		}
	}()

	// Wait for context cancellation or error
	select {
	case err := <-errChan:
		return err
	case <-ctx.Done():
		s.logger.Info("Shutting down gRPC server")
		return nil
	}
}

// Stop gracefully stops the gRPC server
func (s *Server) Stop() {
	s.logger.Info("Stopping gRPC server")
	s.server.GracefulStop()
}

// GetServer returns the underlying gRPC server
func (s *Server) GetServer() *grpc.Server {
	return s.server
}

// GetConfig returns the server configuration
func (s *Server) GetConfig() *ServerConfig {
	return s.config
}
