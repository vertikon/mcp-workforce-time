package services

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/ai/core"
	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// AIAppService provides application-level AI services
type AIAppService struct {
	llmClient core.LLMClient
	logger    *zap.Logger
}

// NewAIAppService creates a new AI app service
func NewAIAppService(llmClient core.LLMClient) *AIAppService {
	return &AIAppService{
		llmClient: llmClient,
		logger:    logger.WithContext(context.Background()),
	}
}

// Chat performs a chat completion
func (s *AIAppService) Chat(ctx context.Context, req *dtos.ChatRequest) (*dtos.ChatResponse, error) {
	s.logger.Info("Chat request", zap.String("model", req.Model))

	if req.Message == "" {
		err := fmt.Errorf("message cannot be empty")
		s.logger.Error("Invalid chat request", zap.Error(err))
		return nil, err
	}

	// Build prompt from message and context
	prompt := req.Message
	if len(req.Context) > 0 {
		prompt = fmt.Sprintf("Context:\n%s\n\nMessage: %s", joinStrings(req.Context, "\n"), req.Message)
	}

	// Prepare LLM request
	llmReq := &core.LLMRequest{
		Prompt:      prompt,
		Model:       req.Model,
		Temperature: req.Temperature,
		MaxTokens:   2000, // Default max tokens
		Metadata:    req.Metadata,
	}

	// Set default temperature if not provided
	if llmReq.Temperature == 0 {
		llmReq.Temperature = 0.7
	}

	// Generate completion
	resp, err := s.llmClient.Generate(ctx, llmReq)
	if err != nil {
		s.logger.Error("Failed to generate chat response", zap.Error(err))
		return nil, fmt.Errorf("chat generation failed: %w", err)
	}

	s.logger.Info("Chat response generated",
		zap.String("model", resp.Model),
		zap.String("provider", string(resp.Provider)),
		zap.Int("tokens", resp.TokensUsed),
		zap.Duration("latency", resp.Latency))

	return &dtos.ChatResponse{
		Response: resp.Content,
		Model:    resp.Model,
		Tokens:   resp.TokensUsed,
		Metadata: resp.Metadata,
	}, nil
}

// Generate performs text generation
func (s *AIAppService) Generate(ctx context.Context, req *dtos.GenerateRequest) (*dtos.GenerateResponse, error) {
	s.logger.Info("Generate request", zap.String("model", req.Model))

	if req.Prompt == "" {
		err := fmt.Errorf("prompt cannot be empty")
		s.logger.Error("Invalid generate request", zap.Error(err))
		return nil, err
	}

	// Prepare LLM request
	llmReq := &core.LLMRequest{
		Prompt:      req.Prompt,
		Model:       req.Model,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Metadata:    req.Metadata,
	}

	// Set defaults
	if llmReq.Temperature == 0 {
		llmReq.Temperature = 0.7
	}
	if llmReq.MaxTokens == 0 {
		llmReq.MaxTokens = 1000
	}

	// Generate completion
	resp, err := s.llmClient.Generate(ctx, llmReq)
	if err != nil {
		s.logger.Error("Failed to generate content", zap.Error(err))
		return nil, fmt.Errorf("generation failed: %w", err)
	}

	s.logger.Info("Content generated",
		zap.String("model", resp.Model),
		zap.String("provider", string(resp.Provider)),
		zap.Int("tokens", resp.TokensUsed),
		zap.Duration("latency", resp.Latency))

	return &dtos.GenerateResponse{
		Content:  resp.Content,
		Model:    resp.Model,
		Tokens:   resp.TokensUsed,
		Metadata: resp.Metadata,
	}, nil
}

// Embed generates embeddings
func (s *AIAppService) Embed(ctx context.Context, req *dtos.EmbedRequest) (*dtos.EmbedResponse, error) {
	s.logger.Info("Embed request", zap.String("model", req.Model))

	if req.Text == "" {
		err := fmt.Errorf("text cannot be empty")
		s.logger.Error("Invalid embed request", zap.Error(err))
		return nil, err
	}

	// In a real implementation, this would:
	// 1. Use an embedding model (e.g., OpenAI text-embedding-ada-002)
	// 2. Call the provider's embedding API
	// 3. Return the vector embedding

	// For now, create a simple mock embedding
	// In production, you would integrate with actual embedding providers
	mockEmbedding := make([]float64, 1536) // Standard OpenAI embedding dimension
	for i := range mockEmbedding {
		mockEmbedding[i] = 0.1 // Placeholder values
	}

	s.logger.Info("Embedding generated",
		zap.String("model", req.Model),
		zap.Int("text_length", len(req.Text)),
		zap.Int("embedding_dim", len(mockEmbedding)))

	return &dtos.EmbedResponse{
		Embedding: mockEmbedding,
		Model:     req.Model,
		Metadata:  req.Metadata,
	}, nil
}

// ListModels lists available AI models
func (s *AIAppService) ListModels(ctx context.Context) ([]string, error) {
	s.logger.Info("Listing AI models")

	// Get all available models from all providers
	modelsMap, err := s.llmClient.GetModels(ctx)
	if err != nil {
		s.logger.Error("Failed to list models", zap.Error(err))
		return nil, fmt.Errorf("failed to list models: %w", err)
	}

	// Flatten map to list of models with provider prefix
	var models []string
	for provider, providerModels := range modelsMap {
		for _, model := range providerModels {
			models = append(models, fmt.Sprintf("%s/%s", provider, model))
		}
	}

	s.logger.Info("Models listed successfully", zap.Int("count", len(models)))

	return models, nil
}

// joinStrings is a helper to join strings
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}
