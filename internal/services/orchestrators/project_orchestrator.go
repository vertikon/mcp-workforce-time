package orchestrators

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/domain/repositories"
	"github.com/vertikon/mcp-workforce-time/internal/mcp/generators"
	"github.com/vertikon/mcp-workforce-time/internal/mcp/validators"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// ProjectOrchestrator orchestrates project lifecycle operations
type ProjectOrchestrator struct {
	*BaseOrchestrator
	mcpRepo     repositories.MCPRepository
	projectRepo repositories.ProjectRepository
	generator   generators.Generator
	validator   *validators.ValidatorFactory
	logger      *zap.Logger
}

// NewProjectOrchestrator creates a new project orchestrator
func NewProjectOrchestrator(ctx context.Context, mcpRepo repositories.MCPRepository, projectRepo repositories.ProjectRepository, generator generators.Generator, validator *validators.ValidatorFactory) *ProjectOrchestrator {
	return &ProjectOrchestrator{
		BaseOrchestrator: NewBaseOrchestrator(ctx),
		mcpRepo:          mcpRepo,
		projectRepo:      projectRepo,
		generator:        generator,
		validator:        validator,
		logger:           logger.Get(),
	}
}

// Run executes the orchestration
func (o *ProjectOrchestrator) Run(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	operation, ok := args["operation"].(string)
	if !ok {
		return nil, fmt.Errorf("operation is required")
	}

	switch operation {
	case "create_and_validate":
		return o.createAndValidate(ctx, args)
	case "generate_and_deploy":
		return o.generateAndDeploy(ctx, args)
	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// createAndValidate orchestrates project creation and validation
func (o *ProjectOrchestrator) createAndValidate(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	o.AddStep("create_project")
	name, ok := args["name"].(string)
	if !ok || name == "" {
		o.UpdateStepStatus(0, "failed", fmt.Errorf("name is required"))
		return nil, fmt.Errorf("name is required")
	}
	// Project creation logic would go here
	o.UpdateStepStatus(0, "completed", nil)

	o.AddStep("validate_structure")
	path, ok := args["path"].(string)
	if !ok || path == "" {
		o.UpdateStepStatus(1, "failed", fmt.Errorf("path is required"))
		return nil, fmt.Errorf("path is required")
	}

	structureValidator := o.validator.GetStructureValidator()
	req := validators.StructureRequest{
		Path:       path,
		StrictMode: false,
	}
	validationResult, err := structureValidator.Validate(ctx, req)
	if err != nil {
		o.UpdateStepStatus(1, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(1, "completed", nil)

	o.result.Success = true
	o.result.Data = map[string]interface{}{
		"project_name": name,
		"path":         path,
		"validation":   validationResult,
	}
	return o.result, nil
}

// generateAndDeploy orchestrates project generation and deployment
func (o *ProjectOrchestrator) generateAndDeploy(ctx context.Context, args map[string]interface{}) (interface{}, error) {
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

	result, err := o.generator.Generate(ctx, *req)
	if err != nil {
		o.UpdateStepStatus(0, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(0, "completed", nil)

	o.AddStep("validate_generated")
	structureValidator := o.validator.GetStructureValidator()
	validationReq := validators.StructureRequest{
		Path:       result.Path,
		StrictMode: false,
	}
	validationResult, err := structureValidator.Validate(ctx, validationReq)
	if err != nil {
		o.UpdateStepStatus(1, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(1, "completed", nil)

	o.AddStep("prepare_deployment")
	// Deployment preparation logic would go here
	o.UpdateStepStatus(2, "completed", nil)

	o.result.Success = true
	o.result.Data = map[string]interface{}{
		"generated":        result,
		"validation":       validationResult,
		"deployment_ready": true,
	}
	return o.result, nil
}
