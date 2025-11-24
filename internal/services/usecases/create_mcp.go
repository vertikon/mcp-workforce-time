package usecases

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/domain/entities"
	"github.com/vertikon/mcp-workforce-time/internal/domain/repositories"
	"github.com/vertikon/mcp-workforce-time/internal/domain/value_objects"
)

// CreateMCPInput represents input for CreateMCP use case
type CreateMCPInput struct {
	Name        string
	Description string
	Stack       string
	Features    []string
}

// Validate validates the input
func (i *CreateMCPInput) Validate() error {
	if i.Name == "" {
		return fmt.Errorf("name is required")
	}
	if i.Stack == "" {
		return fmt.Errorf("stack is required")
	}
	return nil
}

// CreateMCPOutput represents output from CreateMCP use case
type CreateMCPOutput struct {
	MCP   *entities.MCP
	Error error
}

// IsSuccess returns true if the operation was successful
func (o *CreateMCPOutput) IsSuccess() bool {
	return o.Error == nil
}

// GetError returns the error if any
func (o *CreateMCPOutput) GetError() error {
	return o.Error
}

// CreateMCPUseCase implements the CreateMCP use case
type CreateMCPUseCase struct {
	*BaseUseCase
	repo repositories.MCPRepository
}

// NewCreateMCPUseCase creates a new CreateMCP use case
func NewCreateMCPUseCase(ctx context.Context, repo repositories.MCPRepository) *CreateMCPUseCase {
	return &CreateMCPUseCase{
		BaseUseCase: NewBaseUseCase(ctx),
		repo:        repo,
	}
}

// Execute executes the use case
func (uc *CreateMCPUseCase) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	in, ok := input.(*CreateMCPInput)
	if !ok {
		return nil, fmt.Errorf("invalid input type")
	}

	if err := in.Validate(); err != nil {
		return &CreateMCPOutput{Error: err}, err
	}

	stack, err := value_objects.NewStackType(in.Stack)
	if err != nil {
		return &CreateMCPOutput{Error: err}, err
	}

	mcp, err := entities.NewMCP(in.Name, in.Description, stack)
	if err != nil {
		return &CreateMCPOutput{Error: err}, err
	}

	// Add features if provided
	for _, featureName := range in.Features {
		feature, err := value_objects.NewFeature(featureName, value_objects.FeatureStatusEnabled, "")
		if err != nil {
			return &CreateMCPOutput{Error: err}, err
		}
		if err := mcp.AddFeature(feature); err != nil {
			return &CreateMCPOutput{Error: err}, err
		}
	}

	if err := uc.repo.Save(ctx, mcp); err != nil {
		return &CreateMCPOutput{Error: err}, err
	}

	return &CreateMCPOutput{MCP: mcp}, nil
}
