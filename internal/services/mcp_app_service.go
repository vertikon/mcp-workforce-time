package services

import (
	"context"
	"fmt"
	"strconv"

	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
	"github.com/vertikon/mcp-workforce-time/internal/domain/entities"
	"github.com/vertikon/mcp-workforce-time/internal/domain/repositories"
	domainservices "github.com/vertikon/mcp-workforce-time/internal/domain/services"
	"github.com/vertikon/mcp-workforce-time/internal/domain/value_objects"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// MCPAppService provides application-level MCP services
type MCPAppService struct {
	repository    repositories.MCPRepository
	domainService *domainservices.MCPDomainService
	logger        *zap.Logger
}

// NewMCPAppService creates a new MCP app service
func NewMCPAppService(repo repositories.MCPRepository) *MCPAppService {
	return &MCPAppService{
		repository:    repo,
		domainService: domainservices.NewMCPDomainService(),
		logger:        logger.WithContext(context.Background()),
	}
}

// CreateMCP creates a new MCP
func (s *MCPAppService) CreateMCP(ctx context.Context, req *dtos.CreateMCPRequest) (*dtos.MCPResponse, error) {
	s.logger.Info("Creating MCP", zap.String("name", req.Name))

	// Validate request
	if err := req.Validate(); err != nil {
		s.logger.Error("Invalid create MCP request", zap.Error(err))
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Check if MCP with same name already exists
	existingMCP, _ := s.repository.FindByName(ctx, req.Name)
	if existingMCP != nil {
		err := fmt.Errorf("MCP with name '%s' already exists", req.Name)
		s.logger.Error("MCP already exists", zap.Error(err))
		return nil, err
	}

	// Extract stack from config or default to "go"
	stackStr := "go"
	if req.Config != nil {
		if stack, ok := req.Config["stack"].(string); ok && stack != "" {
			stackStr = stack
		}
	}

	// Parse stack type
	stack, err := value_objects.ParseStackType(stackStr)
	if err != nil {
		s.logger.Error("Invalid stack type", zap.Error(err))
		return nil, fmt.Errorf("invalid stack type: %w", err)
	}

	// Create MCP entity
	mcp, err := entities.NewMCP(req.Name, req.Description, stack)
	if err != nil {
		s.logger.Error("Failed to create MCP entity", zap.Error(err))
		return nil, fmt.Errorf("failed to create MCP: %w", err)
	}

	// Set path from config if provided
	if req.Config != nil {
		if path, ok := req.Config["path"].(string); ok && path != "" {
			if err := mcp.SetPath(path); err != nil {
				s.logger.Error("Failed to set MCP path", zap.Error(err))
				return nil, fmt.Errorf("failed to set path: %w", err)
			}
		}
	}

	// Validate MCP (only if path was set)
	if mcp.Path() != "" {
		if err := s.domainService.ValidateMCP(mcp); err != nil {
			s.logger.Error("MCP validation failed", zap.Error(err))
			return nil, fmt.Errorf("validation failed: %w", err)
		}
	}

	// Save MCP
	if err := s.repository.Save(ctx, mcp); err != nil {
		s.logger.Error("Failed to save MCP", zap.Error(err))
		return nil, fmt.Errorf("failed to save MCP: %w", err)
	}

	s.logger.Info("MCP created successfully", zap.String("id", mcp.ID()), zap.String("name", mcp.Name()))

	return s.toDTO(mcp), nil
}

// ListMCPs lists all MCPs
func (s *MCPAppService) ListMCPs(ctx context.Context, limitStr, offsetStr string) ([]*dtos.MCPResponse, error) {
	s.logger.Info("Listing MCPs", zap.String("limit", limitStr), zap.String("offset", offsetStr))

	// Parse pagination parameters
	limit := 100 // default
	offset := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	// List MCPs with filters
	filters := &repositories.MCPFilters{
		Limit:  limit,
		Offset: offset,
	}

	mcps, err := s.repository.List(ctx, filters)
	if err != nil {
		s.logger.Error("Failed to list MCPs", zap.Error(err))
		return nil, fmt.Errorf("failed to list MCPs: %w", err)
	}

	// Convert to DTOs
	responses := make([]*dtos.MCPResponse, 0, len(mcps))
	for _, mcp := range mcps {
		responses = append(responses, s.toDTO(mcp))
	}

	s.logger.Info("MCPs listed successfully", zap.Int("count", len(responses)))

	return responses, nil
}

// GetMCP retrieves an MCP by ID
func (s *MCPAppService) GetMCP(ctx context.Context, id string) (*dtos.MCPResponse, error) {
	s.logger.Info("Getting MCP", zap.String("id", id))

	if id == "" {
		err := fmt.Errorf("MCP ID cannot be empty")
		s.logger.Error("Invalid MCP ID", zap.Error(err))
		return nil, err
	}

	mcp, err := s.repository.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("MCP not found", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("MCP not found: %w", err)
	}

	s.logger.Info("MCP retrieved successfully", zap.String("id", id), zap.String("name", mcp.Name()))

	return s.toDTO(mcp), nil
}

// UpdateMCP updates an MCP
func (s *MCPAppService) UpdateMCP(ctx context.Context, id string, req *dtos.UpdateMCPRequest) (*dtos.MCPResponse, error) {
	s.logger.Info("Updating MCP", zap.String("id", id))

	if err := req.Validate(); err != nil {
		s.logger.Error("Invalid update MCP request", zap.Error(err))
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Find existing MCP
	mcp, err := s.repository.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("MCP not found", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("MCP not found: %w", err)
	}

	// Note: MCP entity doesn't have setters for name/description as they're immutable
	// In a real implementation, you might want to add update methods to the entity
	// For now, we'll update the path if provided in config
	if req.Config != nil {
		if path, ok := req.Config["path"].(string); ok && path != "" {
			if err := mcp.SetPath(path); err != nil {
				s.logger.Error("Failed to update MCP path", zap.Error(err))
				return nil, fmt.Errorf("failed to update path: %w", err)
			}
		}
	}

	// Validate updated MCP
	if mcp.Path() != "" {
		if err := s.domainService.ValidateMCP(mcp); err != nil {
			s.logger.Error("MCP validation failed", zap.Error(err))
			return nil, fmt.Errorf("validation failed: %w", err)
		}
	}

	// Save updated MCP
	if err := s.repository.Save(ctx, mcp); err != nil {
		s.logger.Error("Failed to update MCP", zap.Error(err))
		return nil, fmt.Errorf("failed to update MCP: %w", err)
	}

	s.logger.Info("MCP updated successfully", zap.String("id", id))

	return s.toDTO(mcp), nil
}

// DeleteMCP deletes an MCP
func (s *MCPAppService) DeleteMCP(ctx context.Context, id string) error {
	s.logger.Info("Deleting MCP", zap.String("id", id))

	if id == "" {
		err := fmt.Errorf("MCP ID cannot be empty")
		s.logger.Error("Invalid MCP ID", zap.Error(err))
		return err
	}

	// Check if MCP exists
	_, err := s.repository.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("MCP not found", zap.String("id", id), zap.Error(err))
		return fmt.Errorf("MCP not found: %w", err)
	}

	// Delete MCP
	if err := s.repository.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete MCP", zap.Error(err))
		return fmt.Errorf("failed to delete MCP: %w", err)
	}

	s.logger.Info("MCP deleted successfully", zap.String("id", id))

	return nil
}

// GenerateMCP generates an MCP from a template
func (s *MCPAppService) GenerateMCP(ctx context.Context, req *dtos.GenerateMCPRequest) (*dtos.GenerateMCPResponse, error) {
	s.logger.Info("Generating MCP", zap.String("template_id", req.TemplateID))

	if err := req.Validate(); err != nil {
		s.logger.Error("Invalid generate MCP request", zap.Error(err))
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// In a real implementation, this would:
	// 1. Load the template by ID
	// 2. Apply parameters to the template
	// 3. Generate the MCP project structure
	// 4. Return a job ID for tracking generation progress

	// For now, create a placeholder job ID
	jobID := fmt.Sprintf("job-%s", req.TemplateID)

	s.logger.Info("MCP generation started",
		zap.String("job_id", jobID),
		zap.String("template_id", req.TemplateID),
		zap.String("output_path", req.OutputPath))

	return &dtos.GenerateMCPResponse{
		JobID:  jobID,
		Status: "pending",
	}, nil
}

// ValidateMCP validates an MCP
func (s *MCPAppService) ValidateMCP(ctx context.Context, id string) (*dtos.ValidateMCPResponse, error) {
	s.logger.Info("Validating MCP", zap.String("id", id))

	if id == "" {
		err := fmt.Errorf("MCP ID cannot be empty")
		s.logger.Error("Invalid MCP ID", zap.Error(err))
		return nil, err
	}

	// Find MCP
	mcp, err := s.repository.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("MCP not found", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("MCP not found: %w", err)
	}

	// Validate MCP using domain service
	var validationErrors []string

	if err := mcp.Validate(); err != nil {
		validationErrors = append(validationErrors, err.Error())
	}

	if mcp.Path() != "" {
		if err := s.domainService.ValidateMCP(mcp); err != nil {
			validationErrors = append(validationErrors, err.Error())
		}
	} else {
		validationErrors = append(validationErrors, "MCP path is not set")
	}

	valid := len(validationErrors) == 0

	s.logger.Info("MCP validation completed",
		zap.String("id", id),
		zap.Bool("valid", valid),
		zap.Int("errors", len(validationErrors)))

	return &dtos.ValidateMCPResponse{
		MCPID:  id,
		Valid:  valid,
		Errors: validationErrors,
	}, nil
}

// toDTO converts an MCP entity to a DTO
func (s *MCPAppService) toDTO(mcp *entities.MCP) *dtos.MCPResponse {
	status := "active"
	if !mcp.HasContext() {
		status = "pending_context"
	}

	config := map[string]interface{}{
		"stack": mcp.Stack().String(),
		"path":  mcp.Path(),
	}

	return &dtos.MCPResponse{
		ID:          mcp.ID(),
		Name:        mcp.Name(),
		Description: mcp.Description(),
		Config:      config,
		Status:      status,
		CreatedAt:   mcp.CreatedAt().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   mcp.UpdatedAt().Format("2006-01-02T15:04:05Z"),
	}
}
