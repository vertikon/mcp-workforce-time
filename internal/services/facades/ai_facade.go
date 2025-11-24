package facades

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/ai/core"
	"github.com/vertikon/mcp-workforce-time/internal/services/policies"
)

// AIFacade provides a simplified interface for AI operations
type AIFacade struct {
	*BaseFacade
	llmClient     core.LLMClient
	routingPolicy *policies.AIRoutingPolicy
}

// NewAIFacade creates a new AI facade
func NewAIFacade(ctx context.Context, llmClient core.LLMClient, routingPolicy *policies.AIRoutingPolicy) *AIFacade {
	return &AIFacade{
		BaseFacade:    NewBaseFacade(ctx),
		llmClient:     llmClient,
		routingPolicy: routingPolicy,
	}
}

// Execute executes a facade operation
func (f *AIFacade) Execute(ctx context.Context, operation string, params map[string]interface{}) (interface{}, error) {
	switch operation {
	case "chat":
		return f.chat(ctx, params)
	case "generate":
		return f.generate(ctx, params)
	case "embed":
		return f.embed(ctx, params)
	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// chat performs a chat operation
func (f *AIFacade) chat(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	prompt, ok := params["prompt"].(string)
	if !ok {
		return nil, fmt.Errorf("prompt is required")
	}

	// Apply routing policy
	routingInput := &policies.AIRoutingPolicyInput{
		RequestType: "chat",
		Complexity:  1,
		Metadata:    params,
	}
	if err := f.routingPolicy.Apply(ctx, routingInput); err != nil {
		return nil, err
	}

	req := &core.LLMRequest{
		Prompt:      prompt,
		Model:       routingInput.Model,
		Temperature: 0.7,
		MaxTokens:   1000,
	}

	response, err := f.llmClient.Generate(ctx, req)
	if err != nil {
		return nil, err
	}

	return &FacadeResult{
		Success: true,
		Data:    response,
	}, nil
}

// generate performs a generation operation
func (f *AIFacade) generate(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	prompt, ok := params["prompt"].(string)
	if !ok {
		return nil, fmt.Errorf("prompt is required")
	}

	req := &core.LLMRequest{
		Prompt:      prompt,
		Model:       params["model"].(string),
		Temperature: 0.8,
		MaxTokens:   2000,
	}

	response, err := f.llmClient.Generate(ctx, req)
	if err != nil {
		return nil, err
	}

	return &FacadeResult{
		Success: true,
		Data:    response,
	}, nil
}

// embed performs an embedding operation
func (f *AIFacade) embed(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	_, ok := params["text"].(string)
	if !ok {
		return nil, fmt.Errorf("text is required")
	}

	// Embedding is not directly supported by core.LLMClient
	// This would need to be implemented via a separate embedding client
	// For now, return an error indicating this needs implementation
	return nil, fmt.Errorf("embedding operation not yet implemented for core.LLMClient interface")
}
