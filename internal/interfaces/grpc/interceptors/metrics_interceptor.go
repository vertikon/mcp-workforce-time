package interceptors

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

var (
	// grpcRequestsTotal counts total gRPC requests
	grpcRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_requests_total",
			Help: "Total number of gRPC requests",
		},
		[]string{"method", "code"},
	)

	// grpcRequestDuration tracks gRPC request latency
	grpcRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "grpc_request_duration_seconds",
			Help:    "gRPC request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method"},
	)

	// grpcRequestsInFlight tracks current in-flight requests
	grpcRequestsInFlight = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "grpc_requests_in_flight",
			Help: "Current number of in-flight gRPC requests",
		},
		[]string{"method"},
	)
)

// MetricsInterceptor provides metrics collection for gRPC requests
type MetricsInterceptor struct {
	logger *zap.Logger
}

// NewMetricsInterceptor creates a new metrics interceptor
func NewMetricsInterceptor() *MetricsInterceptor {
	return &MetricsInterceptor{
		logger: logger.WithContext(nil),
	}
}

// Unary returns a unary server interceptor for metrics
func (m *MetricsInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// Increment in-flight requests
		grpcRequestsInFlight.WithLabelValues(info.FullMethod).Inc()
		defer grpcRequestsInFlight.WithLabelValues(info.FullMethod).Dec()

		// Execute handler
		resp, err := handler(ctx, req)

		// Record duration
		duration := time.Since(start).Seconds()
		grpcRequestDuration.WithLabelValues(info.FullMethod).Observe(duration)

		// Record request count
		code := status.Code(err).String()
		grpcRequestsTotal.WithLabelValues(info.FullMethod, code).Inc()

		// Log slow requests (>1s)
		if duration > 1.0 {
			m.logger.Warn("Slow gRPC request",
				zap.String("method", info.FullMethod),
				zap.Duration("duration", time.Since(start)),
				zap.String("code", code),
			)
		}

		return resp, err
	}
}

// Stream returns a stream server interceptor for metrics
func (m *MetricsInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()

		// Increment in-flight requests
		grpcRequestsInFlight.WithLabelValues(info.FullMethod).Inc()
		defer grpcRequestsInFlight.WithLabelValues(info.FullMethod).Dec()

		// Execute handler
		err := handler(srv, ss)

		// Record duration
		duration := time.Since(start).Seconds()
		grpcRequestDuration.WithLabelValues(info.FullMethod).Observe(duration)

		// Record request count
		code := status.Code(err).String()
		grpcRequestsTotal.WithLabelValues(info.FullMethod, code).Inc()

		return err
	}
}

// GetMetrics returns current metrics snapshot
func (m *MetricsInterceptor) GetMetrics() map[string]interface{} {
	return map[string]interface{}{
		"requests_total":     grpcRequestsTotal,
		"request_duration":   grpcRequestDuration,
		"requests_in_flight": grpcRequestsInFlight,
	}
}
