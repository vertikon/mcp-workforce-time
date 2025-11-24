package usecases

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/ai/core"
	"github.com/vertikon/mcp-workforce-time/internal/mcp/generators"
)

// GenerateAgentInput represents input for GenerateAgent use case
type GenerateAgentInput struct {
	Name        string
	Description string
	TemplateID  string
	Config      map[string]interface{}
}

// Validate validates the input
func (i *GenerateAgentInput) Validate() error {
	if i.Name == "" {
		return fmt.Errorf("name is required")
	}
	if i.TemplateID == "" {
		return fmt.Errorf("template_id is required")
	}
	return nil
}

// GenerateAgentOutput represents output from GenerateAgent use case
type GenerateAgentOutput struct {
	JobID  string
	Status string
	Path   string
	Error  error
}

// IsSuccess returns true if the operation was successful
func (o *GenerateAgentOutput) IsSuccess() bool {
	return o.Error == nil
}

// GetError returns the error if any
func (o *GenerateAgentOutput) GetError() error {
	return o.Error
}

// GenerateAgentUseCase implements the GenerateAgent use case
type GenerateAgentUseCase struct {
	*BaseUseCase
	generator generators.Generator
	llmClient core.LLMClient
}

// NewGenerateAgentUseCase creates a new GenerateAgent use case
func NewGenerateAgentUseCase(ctx context.Context, generator generators.Generator, llmClient core.LLMClient) *GenerateAgentUseCase {
	return &GenerateAgentUseCase{
		BaseUseCase: NewBaseUseCase(ctx),
		generator:   generator,
		llmClient:   llmClient,
	}
}

// Execute executes the use case
func (uc *GenerateAgentUseCase) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	in, ok := input.(*GenerateAgentInput)
	if !ok {
		return nil, fmt.Errorf("invalid input type")
	}

	if err := in.Validate(); err != nil {
		return &GenerateAgentOutput{Error: err}, err
	}

	// Generate project from template
	req := &generators.GenerateRequest{
		Name:     in.Name,
		Path:     fmt.Sprintf("./generated/%s", in.Name),
		Features: []string{},
		Config:   in.Config,
	}

	result, err := uc.generator.Generate(ctx, *req)
	if err != nil {
		return &GenerateAgentOutput{Error: err}, err
	}

	return &GenerateAgentOutput{
		JobID:  fmt.Sprintf("job-%s", result.Path),
		Status: "completed",
		Path:   result.Path,
	}, nil
}
