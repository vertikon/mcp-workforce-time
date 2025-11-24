package interceptors

import (
	"context"
	"time"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// RateLimiter defines interface for rate limiting
type RateLimiter interface {
	Allow(key string, limit int, window time.Duration) bool
}

// RateLimitInterceptor provides rate limiting for gRPC requests
type RateLimitInterceptor struct {
	rateLimiter RateLimiter
	limit       int
	window      time.Duration
	logger      *zap.Logger
}

// NewRateLimitInterceptor creates a new rate limit interceptor
func NewRateLimitInterceptor(rateLimiter RateLimiter, limit int, window time.Duration) *RateLimitInterceptor {
	return &RateLimitInterceptor{
		rateLimiter: rateLimiter,
		limit:       limit,
		window:      window,
		logger:      logger.Get(),
	}
}

// Unary returns unary server interceptor
func (r *RateLimitInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Get client identifier
		clientID := "unknown"

		// Try to get user ID from context first
		if userID, ok := ctx.Value("user_id").(string); ok {
			clientID = userID
		} else {
			// Fallback to IP from metadata
			md, ok := metadata.FromIncomingContext(ctx)
			if ok {
				ips := md.Get("x-forwarded-for")
				if len(ips) > 0 {
					clientID = ips[0]
				} else {
					ips = md.Get("x-real-ip")
					if len(ips) > 0 {
						clientID = ips[0]
					}
				}
			}
		}

		// Check rate limit
		if !r.rateLimiter.Allow(clientID, r.limit, r.window) {
			r.logger.Warn("Rate limit exceeded",
				zap.String("client_id", clientID),
				zap.String("method", info.FullMethod),
			)
			return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
		}

		return handler(ctx, req)
	}
}

// Stream returns stream server interceptor
func (r *RateLimitInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		ctx := ss.Context()
		clientID := "unknown"

		if userID, ok := ctx.Value("user_id").(string); ok {
			clientID = userID
		} else {
			md, ok := metadata.FromIncomingContext(ctx)
			if ok {
				ips := md.Get("x-forwarded-for")
				if len(ips) > 0 {
					clientID = ips[0]
				}
			}
		}

		if !r.rateLimiter.Allow(clientID, r.limit, r.window) {
			return status.Error(codes.ResourceExhausted, "rate limit exceeded")
		}

		return handler(srv, ss)
	}
}
