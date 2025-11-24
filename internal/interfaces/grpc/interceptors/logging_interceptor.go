package interceptors

import (
	"context"
	"time"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// LoggingInterceptor provides structured logging for gRPC requests
type LoggingInterceptor struct {
	logger *zap.Logger
}

// NewLoggingInterceptor creates a new logging interceptor
func NewLoggingInterceptor() *LoggingInterceptor {
	return &LoggingInterceptor{
		logger: logger.WithContext(nil),
	}
}

// Unary returns a unary server interceptor for logging
func (l *LoggingInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// Extract peer information
		p, _ := peer.FromContext(ctx)
		clientAddr := "unknown"
		if p != nil {
			clientAddr = p.Addr.String()
		}

		// Log request start
		l.logger.Info("gRPC request started",
			zap.String("method", info.FullMethod),
			zap.String("client", clientAddr),
		)

		// Execute handler
		resp, err := handler(ctx, req)

		// Calculate duration
		duration := time.Since(start)
		code := status.Code(err)

		// Log request completion
		fields := []zap.Field{
			zap.String("method", info.FullMethod),
			zap.String("client", clientAddr),
			zap.Duration("duration", duration),
			zap.String("code", code.String()),
		}

		if err != nil {
			fields = append(fields, zap.Error(err))
			l.logger.Error("gRPC request failed", fields...)
		} else {
			l.logger.Info("gRPC request completed", fields...)
		}

		return resp, err
	}
}

// Stream returns a stream server interceptor for logging
func (l *LoggingInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()

		ctx := ss.Context()
		p, _ := peer.FromContext(ctx)
		clientAddr := "unknown"
		if p != nil {
			clientAddr = p.Addr.String()
		}

		l.logger.Info("gRPC stream started",
			zap.String("method", info.FullMethod),
			zap.String("client", clientAddr),
		)

		err := handler(srv, ss)

		duration := time.Since(start)
		code := status.Code(err)

		fields := []zap.Field{
			zap.String("method", info.FullMethod),
			zap.String("client", clientAddr),
			zap.Duration("duration", duration),
			zap.String("code", code.String()),
		}

		if err != nil {
			fields = append(fields, zap.Error(err))
			l.logger.Error("gRPC stream failed", fields...)
		} else {
			l.logger.Info("gRPC stream completed", fields...)
		}

		return err
	}
}
