package grpc

import (
	"context"

	monitoringv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/monitoring/v1"
	"github.com/vertikon/mcp-workforce-time/internal/interfaces/grpc/converters"
	"github.com/vertikon/mcp-workforce-time/internal/services"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MonitoringServer implements gRPC server for monitoring operations
type MonitoringServer struct {
	monitoringv1.UnimplementedMonitoringServiceServer
	monitoringService *services.MonitoringAppService
	logger            *zap.Logger
}

// NewMonitoringServer creates a new monitoring gRPC server
func NewMonitoringServer(monitoringService *services.MonitoringAppService) *MonitoringServer {
	return &MonitoringServer{
		monitoringService: monitoringService,
		logger:            logger.WithContext(nil),
	}
}

// RegisterService registers the monitoring service with gRPC server
func (s *MonitoringServer) RegisterService(grpcServer *grpc.Server) {
	monitoringv1.RegisterMonitoringServiceServer(grpcServer, s)
	s.logger.Info("Monitoring gRPC service registered")
}

// Name returns the service name
func (s *MonitoringServer) Name() string {
	return "MonitoringService"
}

// GetMetrics handles GetMetrics gRPC request
func (s *MonitoringServer) GetMetrics(ctx context.Context, req *monitoringv1.GetMetricsRequest) (*monitoringv1.GetMetricsResponse, error) {
	s.logger.Info("GetMetrics gRPC call")

	metrics, err := s.monitoringService.GetMetrics(ctx)
	if err != nil {
		s.logger.Error("Failed to get metrics", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return converters.ToProtoGetMetricsResponse(metrics), nil
}

// GetHealth handles GetHealth gRPC request
func (s *MonitoringServer) GetHealth(ctx context.Context, req *monitoringv1.GetHealthRequest) (*monitoringv1.GetHealthResponse, error) {
	s.logger.Info("GetHealth gRPC call")

	health, err := s.monitoringService.GetHealth(ctx)
	if err != nil {
		s.logger.Error("Failed to get health", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return converters.ToProtoGetHealthResponse(health), nil
}

// GetStatus handles GetStatus gRPC request
func (s *MonitoringServer) GetStatus(ctx context.Context, req *monitoringv1.GetStatusRequest) (*monitoringv1.GetStatusResponse, error) {
	s.logger.Info("GetStatus gRPC call")

	statusData, err := s.monitoringService.GetStatus(ctx)
	if err != nil {
		s.logger.Error("Failed to get status", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return converters.ToProtoGetStatusResponse(statusData), nil
}
