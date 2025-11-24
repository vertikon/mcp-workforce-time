package facades

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/ai/knowledge"
)

// KnowledgeFacade provides a simplified interface for knowledge operations
type KnowledgeFacade struct {
	*BaseFacade
	retriever *knowledge.HybridRetriever
}

// NewKnowledgeFacade creates a new knowledge facade
func NewKnowledgeFacade(ctx context.Context, retriever *knowledge.HybridRetriever) *KnowledgeFacade {
	return &KnowledgeFacade{
		BaseFacade: NewBaseFacade(ctx),
		retriever:  retriever,
	}
}

// Execute executes a facade operation
func (f *KnowledgeFacade) Execute(ctx context.Context, operation string, params map[string]interface{}) (interface{}, error) {
	switch operation {
	case "search":
		return f.search(ctx, params)
	case "retrieve":
		return f.retrieve(ctx, params)
	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// search performs a knowledge search
func (f *KnowledgeFacade) search(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	query, ok := params["query"].(string)
	if !ok {
		return nil, fmt.Errorf("query is required")
	}

	limit := 10
	if l, ok := params["limit"].(int); ok {
		limit = l
	}

	knowledgeCtx, err := f.retriever.Retrieve(ctx, query, limit)
	if err != nil {
		return nil, err
	}

	return &FacadeResult{
		Success: true,
		Data:    knowledgeCtx,
	}, nil
}

// retrieve retrieves knowledge by ID
func (f *KnowledgeFacade) retrieve(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	id, ok := params["id"].(string)
	if !ok {
		return nil, fmt.Errorf("id is required")
	}

	// In a real implementation, this would retrieve by ID
	// For now, use search with ID as query
	knowledgeCtx, err := f.retriever.Retrieve(ctx, id, 1)
	if err != nil {
		return nil, err
	}

	if len(knowledgeCtx.Results) == 0 {
		return nil, fmt.Errorf("knowledge not found: %s", id)
	}

	return &FacadeResult{
		Success: true,
		Data:    knowledgeCtx.Results[0],
	}, nil
}
