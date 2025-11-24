package orchestrators

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/ai/core"
	"github.com/vertikon/mcp-workforce-time/internal/ai/knowledge"
	"github.com/vertikon/mcp-workforce-time/internal/ai/memory"
	"github.com/vertikon/mcp-workforce-time/internal/domain/entities"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// AIOrchestrator orchestrates AI-related operations across multiple modules
type AIOrchestrator struct {
	*BaseOrchestrator
	llmClient          core.LLMClient
	knowledgeRetriever *knowledge.HybridRetriever
	memoryStore        *memory.MemoryStore
	logger             *zap.Logger
}

// NewAIOrchestrator creates a new AI orchestrator
func NewAIOrchestrator(ctx context.Context, llmClient core.LLMClient, retriever *knowledge.HybridRetriever, memoryStore *memory.MemoryStore) *AIOrchestrator {
	return &AIOrchestrator{
		BaseOrchestrator:   NewBaseOrchestrator(ctx),
		llmClient:          llmClient,
		knowledgeRetriever: retriever,
		memoryStore:        memoryStore,
		logger:             logger.Get(),
	}
}

// Run executes the orchestration
func (o *AIOrchestrator) Run(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	operation, ok := args["operation"].(string)
	if !ok {
		return nil, fmt.Errorf("operation is required")
	}

	switch operation {
	case "chat":
		return o.chatWithContext(ctx, args)
	case "generate":
		return o.generateWithMemory(ctx, args)
	case "retrieve":
		return o.retrieveKnowledge(ctx, args)
	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// chatWithContext orchestrates chat with knowledge context and memory
func (o *AIOrchestrator) chatWithContext(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	o.AddStep("retrieve_context")
	query, ok := args["query"].(string)
	if !ok || query == "" {
		o.UpdateStepStatus(0, "failed", fmt.Errorf("query is required"))
		return nil, fmt.Errorf("query is required")
	}

	// Retrieve relevant knowledge
	knowledgeCtx, err := o.knowledgeRetriever.Retrieve(ctx, query, 5)
	if err != nil {
		o.UpdateStepStatus(0, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(0, "completed", nil)

	o.AddStep("retrieve_memory")
	// Retrieve relevant memory - simplified for now
	var memories []*entities.Memory
	o.UpdateStepStatus(1, "completed", nil)

	o.AddStep("build_prompt")
	// Build prompt with context
	prompt := o.buildPromptWithContext(query, knowledgeCtx.Results, memories)
	o.UpdateStepStatus(2, "completed", nil)

	o.AddStep("call_llm")
	req := &core.LLMRequest{
		Prompt:      prompt,
		Model:       args["model"].(string),
		Temperature: 0.7,
		MaxTokens:   1000,
	}
	if temp, ok := args["temperature"].(float64); ok {
		req.Temperature = temp
	}
	if maxTokens, ok := args["max_tokens"].(int); ok {
		req.MaxTokens = maxTokens
	}

	response, err := o.llmClient.Generate(ctx, req)
	if err != nil {
		o.UpdateStepStatus(3, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(3, "completed", nil)

	o.AddStep("store_memory")
	// Store interaction in memory (simplified - would need session ID)
	// For now, skip memory storage as it requires proper session management
	// if sessionID, ok := args["session_id"].(string); ok {
	// 	episodicMem := &entities.EpisodicMemory{
	// 		Memory: entities.NewMemory(entities.MemoryTypeEpisodic, query, map[string]interface{}{
	// 			"response": response.Content,
	// 		}),
	// 	}
	// 	if err := o.memoryStore.SaveEpisodic(ctx, episodicMem); err != nil {
	// 		o.logger.Warn("Failed to store memory", zap.Error(err))
	// 	}
	// }
	o.UpdateStepStatus(4, "completed", nil)

	o.result.Success = true
	o.result.Data = response
	return o.result, nil
}

// generateWithMemory orchestrates generation with memory context
func (o *AIOrchestrator) generateWithMemory(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	o.AddStep("retrieve_memory")
	prompt, ok := args["prompt"].(string)
	if !ok || prompt == "" {
		o.UpdateStepStatus(0, "failed", fmt.Errorf("prompt is required"))
		return nil, fmt.Errorf("prompt is required")
	}

	// Retrieve memory (simplified - would need session ID)
	// For now, use empty memories as we don't have session management
	var memories []*entities.Memory
	if sessionID, ok := args["session_id"].(string); ok && sessionID != "" {
		episodicMemories, err := o.memoryStore.GetEpisodic(ctx, sessionID)
		if err != nil {
			o.logger.Warn("Failed to retrieve memory", zap.Error(err))
		} else {
			memories = make([]*entities.Memory, len(episodicMemories))
			for i, em := range episodicMemories {
				memories[i] = em.Memory
			}
		}
	}
	o.UpdateStepStatus(0, "completed", nil)

	o.AddStep("enhance_prompt")
	enhancedPrompt := o.enhancePromptWithMemory(prompt, memories)
	o.UpdateStepStatus(1, "completed", nil)

	o.AddStep("generate")
	req := &core.LLMRequest{
		Prompt:      enhancedPrompt,
		Model:       args["model"].(string),
		Temperature: 0.8,
		MaxTokens:   2000,
	}
	response, err := o.llmClient.Generate(ctx, req)
	if err != nil {
		o.UpdateStepStatus(2, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(2, "completed", nil)

	o.result.Success = true
	o.result.Data = response
	return o.result, nil
}

// retrieveKnowledge orchestrates knowledge retrieval
func (o *AIOrchestrator) retrieveKnowledge(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	o.AddStep("retrieve")
	query, ok := args["query"].(string)
	if !ok || query == "" {
		o.UpdateStepStatus(0, "failed", fmt.Errorf("query is required"))
		return nil, fmt.Errorf("query is required")
	}

	limit := 10
	if l, ok := args["limit"].(int); ok {
		limit = l
	}

	knowledgeCtx, err := o.knowledgeRetriever.Retrieve(ctx, query, limit)
	if err != nil {
		o.UpdateStepStatus(0, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(0, "completed", nil)

	o.result.Success = true
	o.result.Data = knowledgeCtx
	return o.result, nil
}

// buildPromptWithContext builds a prompt with knowledge and memory context
func (o *AIOrchestrator) buildPromptWithContext(query string, knowledgeResults []*knowledge.RetrievalResult, memories []*entities.Memory) string {
	prompt := "Context:\n"

	if len(knowledgeResults) > 0 {
		prompt += "\nRelevant Knowledge:\n"
		for i, result := range knowledgeResults {
			prompt += fmt.Sprintf("%d. %s\n", i+1, result.Content)
		}
	}

	if len(memories) > 0 {
		prompt += "\nRelevant Memories:\n"
		for i, mem := range memories {
			prompt += fmt.Sprintf("%d. %s\n", i+1, mem.Content())
		}
	}

	prompt += "\n\nQuestion: " + query + "\n\nAnswer:"
	return prompt
}

// enhancePromptWithMemory enhances a prompt with memory context
func (o *AIOrchestrator) enhancePromptWithMemory(prompt string, memories []*entities.Memory) string {
	if len(memories) == 0 {
		return prompt
	}

	enhanced := "Previous Context:\n"
	for i, mem := range memories {
		enhanced += fmt.Sprintf("%d. %s\n", i+1, mem.Content())
	}
	enhanced += "\n\n" + prompt
	return enhanced
}
