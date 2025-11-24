package facades

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/domain/repositories"
	"github.com/vertikon/mcp-workforce-time/internal/mcp/generators"
)

// MCPFacade provides a simplified interface for MCP operations
type MCPFacade struct {
	*BaseFacade
	mcpRepo   repositories.MCPRepository
	generator generators.Generator
}

// NewMCPFacade creates a new MCP facade
func NewMCPFacade(ctx context.Context, mcpRepo repositories.MCPRepository, generator generators.Generator) *MCPFacade {
	return &MCPFacade{
		BaseFacade: NewBaseFacade(ctx),
		mcpRepo:    mcpRepo,
		generator:  generator,
	}
}

// Execute executes a facade operation
func (f *MCPFacade) Execute(ctx context.Context, operation string, params map[string]interface{}) (interface{}, error) {
	switch operation {
	case "create":
		return f.create(ctx, params)
	case "generate":
		return f.generate(ctx, params)
	case "list":
		return f.list(ctx, params)
	case "get":
		return f.get(ctx, params)
	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// create creates a new MCP
func (f *MCPFacade) create(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	name, ok := params["name"].(string)
	if !ok {
		return nil, fmt.Errorf("name is required")
	}

	mcp, err := f.mcpRepo.FindByName(ctx, name)
	if err == nil && mcp != nil {
		return &FacadeResult{
			Success: true,
			Data:    mcp,
		}, nil
	}

	// Create new MCP would go here
	return &FacadeResult{
		Success: true,
		Data:    map[string]interface{}{"name": name},
	}, nil
}

// generate generates an MCP from template
func (f *MCPFacade) generate(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	name, ok := params["name"].(string)
	if !ok {
		return nil, fmt.Errorf("name is required")
	}

	req := &generators.GenerateRequest{
		Name:     name,
		Path:     params["path"].(string),
		Features: []string{},
		Config:   make(map[string]interface{}),
	}

	result, err := f.generator.Generate(ctx, *req)
	if err != nil {
		return nil, err
	}

	return &FacadeResult{
		Success: true,
		Data:    result,
	}, nil
}

// list lists MCPs
func (f *MCPFacade) list(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	filters := &repositories.MCPFilters{
		Limit:  100,
		Offset: 0,
	}

	mcps, err := f.mcpRepo.List(ctx, filters)
	if err != nil {
		return nil, err
	}

	return &FacadeResult{
		Success: true,
		Data:    mcps,
	}, nil
}

// get gets an MCP by ID
func (f *MCPFacade) get(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	id, ok := params["id"].(string)
	if !ok {
		return nil, fmt.Errorf("id is required")
	}

	mcp, err := f.mcpRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &FacadeResult{
		Success: true,
		Data:    mcp,
	}, nil
}
