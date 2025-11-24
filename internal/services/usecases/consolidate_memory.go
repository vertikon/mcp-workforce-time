package usecases

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/ai/memory"
	"github.com/vertikon/mcp-workforce-time/internal/domain/entities"
)

// ConsolidateMemoryInput represents input for ConsolidateMemory use case
type ConsolidateMemoryInput struct {
	SessionID string
	Limit     int
}

// Validate validates the input
func (i *ConsolidateMemoryInput) Validate() error {
	if i.SessionID == "" {
		return fmt.Errorf("session_id is required")
	}
	if i.Limit <= 0 {
		i.Limit = 100
	}
	return nil
}

// ConsolidateMemoryOutput represents output from ConsolidateMemory use case
type ConsolidateMemoryOutput struct {
	Consolidated bool
	Count        int
	Error        error
}

// IsSuccess returns true if the operation was successful
func (o *ConsolidateMemoryOutput) IsSuccess() bool {
	return o.Error == nil
}

// GetError returns the error if any
func (o *ConsolidateMemoryOutput) GetError() error {
	return o.Error
}

// ConsolidateMemoryUseCase implements the ConsolidateMemory use case
type ConsolidateMemoryUseCase struct {
	*BaseUseCase
	memoryStore *memory.MemoryStore
}

// NewConsolidateMemoryUseCase creates a new ConsolidateMemory use case
func NewConsolidateMemoryUseCase(ctx context.Context, memoryStore *memory.MemoryStore) *ConsolidateMemoryUseCase {
	return &ConsolidateMemoryUseCase{
		BaseUseCase: NewBaseUseCase(ctx),
		memoryStore: memoryStore,
	}
}

// Execute executes the use case
func (uc *ConsolidateMemoryUseCase) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	in, ok := input.(*ConsolidateMemoryInput)
	if !ok {
		return nil, fmt.Errorf("invalid input type")
	}

	if err := in.Validate(); err != nil {
		return &ConsolidateMemoryOutput{Error: err}, err
	}

	// Retrieve episodic memories
	episodicMemories, err := uc.memoryStore.GetEpisodic(ctx, in.SessionID)
	if err != nil {
		return &ConsolidateMemoryOutput{Error: err}, err
	}

	// Limit results
	if len(episodicMemories) > in.Limit {
		episodicMemories = episodicMemories[:in.Limit]
	}

	// Consolidate into semantic memory
	consolidatedCount := 0
	for _, mem := range episodicMemories {
		// Create semantic memory from episodic
		semanticMem := &entities.SemanticMemory{
			Memory: mem.Memory,
		}

		if err := uc.memoryStore.SaveSemantic(ctx, semanticMem); err != nil {
			continue
		}
		consolidatedCount++
	}

	return &ConsolidateMemoryOutput{
		Consolidated: true,
		Count:        consolidatedCount,
	}, nil
}
