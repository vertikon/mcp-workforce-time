package interceptors

import (
	"context"
	"strings"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AuthInterceptor provides authentication and authorization for gRPC requests
type AuthInterceptor struct {
	logger        *zap.Logger
	enabled       bool
	allowedTokens map[string]bool
}

// NewAuthInterceptor creates a new authentication interceptor
func NewAuthInterceptor(enabled bool, allowedTokens []string) *AuthInterceptor {
	tokenMap := make(map[string]bool)
	for _, token := range allowedTokens {
		tokenMap[token] = true
	}

	return &AuthInterceptor{
		logger:        logger.WithContext(nil),
		enabled:       enabled,
		allowedTokens: tokenMap,
	}
}

// Unary returns a unary server interceptor for authentication
func (a *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		if !a.enabled {
			return handler(ctx, req)
		}

		// Skip auth for health check endpoints
		if strings.Contains(info.FullMethod, "GetHealth") ||
			strings.Contains(info.FullMethod, "GetStatus") {
			return handler(ctx, req)
		}

		// Extract metadata
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			a.logger.Warn("No metadata found in request", zap.String("method", info.FullMethod))
			return nil, status.Error(codes.Unauthenticated, "authentication required")
		}

		// Check for authorization token
		authHeaders := md.Get("authorization")
		if len(authHeaders) == 0 {
			a.logger.Warn("No authorization header found", zap.String("method", info.FullMethod))
			return nil, status.Error(codes.Unauthenticated, "authorization token required")
		}

		// Extract token (Bearer <token> or just <token>)
		token := authHeaders[0]
		if strings.HasPrefix(token, "Bearer ") {
			token = strings.TrimPrefix(token, "Bearer ")
		}
		token = strings.TrimSpace(token)

		// Validate token
		if !a.allowedTokens[token] {
			a.logger.Warn("Invalid token", zap.String("method", info.FullMethod))
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		// Add token to context for downstream use
		ctx = context.WithValue(ctx, "auth_token", token)

		a.logger.Debug("Request authenticated", zap.String("method", info.FullMethod))
		return handler(ctx, req)
	}
}

// Stream returns a stream server interceptor for authentication
func (a *AuthInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		if !a.enabled {
			return handler(srv, ss)
		}

		ctx := ss.Context()

		// Skip auth for health check endpoints
		if strings.Contains(info.FullMethod, "GetHealth") ||
			strings.Contains(info.FullMethod, "GetStatus") {
			return handler(srv, ss)
		}

		// Extract metadata
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			a.logger.Warn("No metadata found in stream request", zap.String("method", info.FullMethod))
			return status.Error(codes.Unauthenticated, "authentication required")
		}

		// Check for authorization token
		authHeaders := md.Get("authorization")
		if len(authHeaders) == 0 {
			a.logger.Warn("No authorization header in stream", zap.String("method", info.FullMethod))
			return status.Error(codes.Unauthenticated, "authorization token required")
		}

		// Extract and validate token
		token := authHeaders[0]
		if strings.HasPrefix(token, "Bearer ") {
			token = strings.TrimPrefix(token, "Bearer ")
		}
		token = strings.TrimSpace(token)

		if !a.allowedTokens[token] {
			a.logger.Warn("Invalid token in stream", zap.String("method", info.FullMethod))
			return status.Error(codes.Unauthenticated, "invalid token")
		}

		return handler(srv, ss)
	}
}
