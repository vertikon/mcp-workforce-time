package orchestrators

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/domain/entities"
	"github.com/vertikon/mcp-workforce-time/internal/domain/repositories"
	"github.com/vertikon/mcp-workforce-time/internal/domain/value_objects"
	"github.com/vertikon/mcp-workforce-time/internal/mcp/generators"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// MCPOrchestrator orchestrates MCP-related operations across multiple modules
type MCPOrchestrator struct {
	*BaseOrchestrator
	mcpRepo   repositories.MCPRepository
	generator generators.Generator
	logger    *zap.Logger
}

// NewMCPOrchestrator creates a new MCP orchestrator
func NewMCPOrchestrator(ctx context.Context, mcpRepo repositories.MCPRepository, generator generators.Generator) *MCPOrchestrator {
	return &MCPOrchestrator{
		BaseOrchestrator: NewBaseOrchestrator(ctx),
		mcpRepo:          mcpRepo,
		generator:        generator,
		logger:           logger.Get(),
	}
}

// Run executes the orchestration
func (o *MCPOrchestrator) Run(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	operation, ok := args["operation"].(string)
	if !ok {
		return nil, fmt.Errorf("operation is required")
	}

	switch operation {
	case "create":
		return o.createMCP(ctx, args)
	case "generate":
		return o.generateMCP(ctx, args)
	case "validate":
		return o.validateMCP(ctx, args)
	case "deploy":
		return o.deployMCP(ctx, args)
	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// createMCP orchestrates MCP creation
func (o *MCPOrchestrator) createMCP(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	o.AddStep("validate_input")
	name, ok := args["name"].(string)
	if !ok || name == "" {
		o.UpdateStepStatus(0, "failed", fmt.Errorf("name is required"))
		return nil, fmt.Errorf("name is required")
	}
	o.UpdateStepStatus(0, "completed", nil)

	o.AddStep("create_entity")
	stackStr, _ := args["stack"].(string)
	if stackStr == "" {
		stackStr = "go-premium"
	}
	stack, err := value_objects.NewStackType(stackStr)
	if err != nil {
		o.UpdateStepStatus(1, "failed", err)
		return nil, err
	}
	desc, _ := args["description"].(string)
	mcp, err := entities.NewMCP(name, desc, stack)
	if err != nil {
		o.UpdateStepStatus(1, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(1, "completed", nil)

	o.AddStep("save_to_repository")
	if err := o.mcpRepo.Save(ctx, mcp); err != nil {
		o.UpdateStepStatus(2, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(2, "completed", nil)

	o.result.Success = true
	o.result.Data = mcp
	return o.result, nil
}

// generateMCP orchestrates MCP generation from template
func (o *MCPOrchestrator) generateMCP(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	o.AddStep("validate_template")
	templateID, ok := args["template_id"].(string)
	if !ok || templateID == "" {
		o.UpdateStepStatus(0, "failed", fmt.Errorf("template_id is required"))
		return nil, fmt.Errorf("template_id is required")
	}
	o.UpdateStepStatus(0, "completed", nil)

	o.AddStep("generate_project")
	req := &generators.GenerateRequest{
		Name:     args["name"].(string),
		Path:     args["path"].(string),
		Features: []string{},
		Config:   make(map[string]interface{}),
	}
	if features, ok := args["features"].([]string); ok {
		req.Features = features
	}
	if config, ok := args["config"].(map[string]interface{}); ok {
		req.Config = config
	}

	result, err := o.generator.Generate(ctx, *req)
	if err != nil {
		o.UpdateStepStatus(1, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(1, "completed", nil)

	o.result.Success = true
	o.result.Data = result
	return o.result, nil
}

// validateMCP orchestrates MCP validation
func (o *MCPOrchestrator) validateMCP(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	o.AddStep("load_mcp")
	mcpID, ok := args["mcp_id"].(string)
	if !ok || mcpID == "" {
		o.UpdateStepStatus(0, "failed", fmt.Errorf("mcp_id is required"))
		return nil, fmt.Errorf("mcp_id is required")
	}

	mcp, err := o.mcpRepo.FindByID(ctx, mcpID)
	if err != nil {
		o.UpdateStepStatus(0, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(0, "completed", nil)

	o.AddStep("validate_structure")
	if err := mcp.Validate(); err != nil {
		o.UpdateStepStatus(1, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(1, "completed", nil)

	o.result.Success = true
	o.result.Data = map[string]interface{}{
		"valid":  true,
		"mcp_id": mcpID,
	}
	return o.result, nil
}

// deployMCP orchestrates MCP deployment
func (o *MCPOrchestrator) deployMCP(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	o.AddStep("load_mcp")
	mcpID, ok := args["mcp_id"].(string)
	if !ok || mcpID == "" {
		o.UpdateStepStatus(0, "failed", fmt.Errorf("mcp_id is required"))
		return nil, fmt.Errorf("mcp_id is required")
	}

	mcp, err := o.mcpRepo.FindByID(ctx, mcpID)
	if err != nil {
		o.UpdateStepStatus(0, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(0, "completed", nil)

	o.AddStep("validate_deployment")
	if mcp.Path() == "" {
		o.UpdateStepStatus(1, "failed", fmt.Errorf("MCP path is not set"))
		return nil, fmt.Errorf("MCP path is not set")
	}
	o.UpdateStepStatus(1, "completed", nil)

	o.AddStep("prepare_deployment")
	// In a real implementation, this would prepare deployment artifacts
	o.UpdateStepStatus(2, "completed", nil)

	o.result.Success = true
	o.result.Data = map[string]interface{}{
		"deployed": true,
		"mcp_id":   mcpID,
		"path":     mcp.Path(),
	}
	return o.result, nil
}
