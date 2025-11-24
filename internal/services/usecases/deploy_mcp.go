package usecases

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/domain/repositories"
)

// DeployMCPInput represents input for DeployMCP use case
type DeployMCPInput struct {
	MCPID  string
	Target string
	Config map[string]interface{}
}

// Validate validates the input
func (i *DeployMCPInput) Validate() error {
	if i.MCPID == "" {
		return fmt.Errorf("mcp_id is required")
	}
	if i.Target == "" {
		i.Target = "local"
	}
	return nil
}

// DeployMCPOutput represents output from DeployMCP use case
type DeployMCPOutput struct {
	Deployed     bool
	DeploymentID string
	Status       string
	Error        error
}

// IsSuccess returns true if the operation was successful
func (o *DeployMCPOutput) IsSuccess() bool {
	return o.Error == nil && o.Deployed
}

// GetError returns the error if any
func (o *DeployMCPOutput) GetError() error {
	return o.Error
}

// DeployMCPUseCase implements the DeployMCP use case
type DeployMCPUseCase struct {
	*BaseUseCase
	mcpRepo repositories.MCPRepository
}

// NewDeployMCPUseCase creates a new DeployMCP use case
func NewDeployMCPUseCase(ctx context.Context, mcpRepo repositories.MCPRepository) *DeployMCPUseCase {
	return &DeployMCPUseCase{
		BaseUseCase: NewBaseUseCase(ctx),
		mcpRepo:     mcpRepo,
	}
}

// Execute executes the use case
func (uc *DeployMCPUseCase) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	in, ok := input.(*DeployMCPInput)
	if !ok {
		return nil, fmt.Errorf("invalid input type")
	}

	if err := in.Validate(); err != nil {
		return &DeployMCPOutput{Error: err}, err
	}

	// Load MCP
	mcp, err := uc.mcpRepo.FindByID(ctx, in.MCPID)
	if err != nil {
		return &DeployMCPOutput{Error: err}, err
	}

	// Validate MCP is ready for deployment
	if mcp.Path() == "" {
		return &DeployMCPOutput{Error: fmt.Errorf("MCP path is not set")}, fmt.Errorf("MCP path is not set")
	}

	// Deploy based on target
	deploymentID := fmt.Sprintf("deploy-%s-%d", in.MCPID, len(in.Config))
	status := "deployed"

	// In a real implementation, this would:
	// - Prepare deployment artifacts
	// - Deploy to target (local/cloud/k8s)
	// - Monitor deployment status
	// - Update MCP status

	return &DeployMCPOutput{
		Deployed:     true,
		DeploymentID: deploymentID,
		Status:       status,
	}, nil
}
