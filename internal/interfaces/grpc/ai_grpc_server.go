package grpc

import (
	"context"

	aiv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/ai/v1"
	"github.com/vertikon/mcp-workforce-time/internal/interfaces/grpc/converters"
	"github.com/vertikon/mcp-workforce-time/internal/services"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AIServer implements gRPC server for AI operations
type AIServer struct {
	aiv1.UnimplementedAIServiceServer
	aiService *services.AIAppService
	logger    *zap.Logger
}

// NewAIServer creates a new AI gRPC server
func NewAIServer(aiService *services.AIAppService) *AIServer {
	return &AIServer{
		aiService: aiService,
		logger:    logger.WithContext(nil),
	}
}

// RegisterService registers the AI service with gRPC server
func (s *AIServer) RegisterService(grpcServer *grpc.Server) {
	aiv1.RegisterAIServiceServer(grpcServer, s)
	s.logger.Info("AI gRPC service registered")
}

// Name returns the service name
func (s *AIServer) Name() string {
	return "AIService"
}

// Chat handles Chat gRPC request
func (s *AIServer) Chat(ctx context.Context, req *aiv1.ChatRequest) (*aiv1.ChatResponse, error) {
	s.logger.Info("Chat gRPC call", zap.String("model", req.Model))

	if req.Message == "" {
		return nil, status.Error(codes.InvalidArgument, "message cannot be empty")
	}

	dtoReq := converters.ToDTOChatRequest(req)
	dtoResp, err := s.aiService.Chat(ctx, dtoReq)
	if err != nil {
		s.logger.Error("Failed to process chat", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return converters.ToProtoChatResponse(dtoResp), nil
}

// Generate handles Generate gRPC request
func (s *AIServer) Generate(ctx context.Context, req *aiv1.GenerateRequest) (*aiv1.GenerateResponse, error) {
	s.logger.Info("Generate gRPC call", zap.String("model", req.Model))

	if req.Prompt == "" {
		return nil, status.Error(codes.InvalidArgument, "prompt cannot be empty")
	}

	dtoReq := converters.ToDTOGenerateRequest(req)
	dtoResp, err := s.aiService.Generate(ctx, dtoReq)
	if err != nil {
		s.logger.Error("Failed to generate", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return converters.ToProtoGenerateResponse(dtoResp), nil
}

// Embed handles Embed gRPC request
func (s *AIServer) Embed(ctx context.Context, req *aiv1.EmbedRequest) (*aiv1.EmbedResponse, error) {
	s.logger.Info("Embed gRPC call", zap.String("model", req.Model))

	if req.Text == "" {
		return nil, status.Error(codes.InvalidArgument, "text cannot be empty")
	}

	dtoReq := converters.ToDTOEmbedRequest(req)
	dtoResp, err := s.aiService.Embed(ctx, dtoReq)
	if err != nil {
		s.logger.Error("Failed to generate embedding", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return converters.ToProtoEmbedResponse(dtoResp), nil
}

// ListModels handles ListModels gRPC request
func (s *AIServer) ListModels(ctx context.Context, req *aiv1.ListModelsRequest) (*aiv1.ListModelsResponse, error) {
	s.logger.Info("ListModels gRPC call")

	models, err := s.aiService.ListModels(ctx)
	if err != nil {
		s.logger.Error("Failed to list models", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &aiv1.ListModelsResponse{
		Models: models,
	}, nil
}
