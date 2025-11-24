package services

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
	"github.com/vertikon/mcp-workforce-time/internal/domain/entities"
	"github.com/vertikon/mcp-workforce-time/internal/domain/repositories"
	"github.com/vertikon/mcp-workforce-time/internal/domain/value_objects"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// TemplateAppService provides application-level template services
type TemplateAppService struct {
	repository repositories.TemplateRepository
	logger     *zap.Logger
}

// NewTemplateAppService creates a new template app service
func NewTemplateAppService(repo repositories.TemplateRepository) *TemplateAppService {
	return &TemplateAppService{
		repository: repo,
		logger:     logger.WithContext(context.Background()),
	}
}

// CreateTemplate creates a new template
func (s *TemplateAppService) CreateTemplate(ctx context.Context, req *dtos.CreateTemplateRequest) (*dtos.TemplateResponse, error) {
	s.logger.Info("Creating template", zap.String("name", req.Name))

	// Validate request
	if err := req.Validate(); err != nil {
		s.logger.Error("Invalid create template request", zap.Error(err))
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Check if template with same name already exists
	existingTemplate, _ := s.repository.FindByName(ctx, req.Name)
	if existingTemplate != nil {
		err := fmt.Errorf("template with name '%s' already exists", req.Name)
		s.logger.Error("Template already exists", zap.Error(err))
		return nil, err
	}

	// Extract stack from metadata or default to "go"
	stackStr := "go"
	if req.Metadata != nil {
		if stack, ok := req.Metadata["stack"].(string); ok && stack != "" {
			stackStr = stack
		}
	}

	// Parse stack type
	stack, err := value_objects.ParseStackType(stackStr)
	if err != nil {
		s.logger.Error("Invalid stack type", zap.Error(err))
		return nil, fmt.Errorf("invalid stack type: %w", err)
	}

	// Create template entity
	template, err := entities.NewTemplate(req.Name, req.Description, stack, req.Content)
	if err != nil {
		s.logger.Error("Failed to create template entity", zap.Error(err))
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	// Save template
	if err := s.repository.Save(ctx, template); err != nil {
		s.logger.Error("Failed to save template", zap.Error(err))
		return nil, fmt.Errorf("failed to save template: %w", err)
	}

	s.logger.Info("Template created successfully",
		zap.String("id", template.ID()),
		zap.String("name", template.Name()))

	return s.toDTO(template), nil
}

// ListTemplates lists all templates
func (s *TemplateAppService) ListTemplates(ctx context.Context) ([]*dtos.TemplateResponse, error) {
	s.logger.Info("Listing templates")

	// List templates with no filters (get all)
	templates, err := s.repository.List(ctx, nil)
	if err != nil {
		s.logger.Error("Failed to list templates", zap.Error(err))
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}

	// Convert to DTOs
	responses := make([]*dtos.TemplateResponse, 0, len(templates))
	for _, template := range templates {
		responses = append(responses, s.toDTO(template))
	}

	s.logger.Info("Templates listed successfully", zap.Int("count", len(responses)))

	return responses, nil
}

// GetTemplate retrieves a template by ID
func (s *TemplateAppService) GetTemplate(ctx context.Context, id string) (*dtos.TemplateResponse, error) {
	s.logger.Info("Getting template", zap.String("id", id))

	if id == "" {
		err := fmt.Errorf("template ID cannot be empty")
		s.logger.Error("Invalid template ID", zap.Error(err))
		return nil, err
	}

	template, err := s.repository.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("Template not found", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("template not found: %w", err)
	}

	s.logger.Info("Template retrieved successfully",
		zap.String("id", id),
		zap.String("name", template.Name()))

	return s.toDTO(template), nil
}

// UpdateTemplate updates a template
func (s *TemplateAppService) UpdateTemplate(ctx context.Context, id string, req *dtos.UpdateTemplateRequest) (*dtos.TemplateResponse, error) {
	s.logger.Info("Updating template", zap.String("id", id))

	if err := req.Validate(); err != nil {
		s.logger.Error("Invalid update template request", zap.Error(err))
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Find existing template
	template, err := s.repository.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("Template not found", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Update content if provided
	if req.Content != "" {
		if err := template.SetContent(req.Content); err != nil {
			s.logger.Error("Failed to update template content", zap.Error(err))
			return nil, fmt.Errorf("failed to update content: %w", err)
		}
		// Increment version when content changes
		template.IncrementVersion()
	}

	// Note: Template entity doesn't have setters for name/description as they might be immutable
	// In a real implementation, you might want to add update methods to the entity

	// Save updated template
	if err := s.repository.Save(ctx, template); err != nil {
		s.logger.Error("Failed to update template", zap.Error(err))
		return nil, fmt.Errorf("failed to update template: %w", err)
	}

	s.logger.Info("Template updated successfully",
		zap.String("id", id),
		zap.Int("version", template.Version()))

	return s.toDTO(template), nil
}

// DeleteTemplate deletes a template
func (s *TemplateAppService) DeleteTemplate(ctx context.Context, id string) error {
	s.logger.Info("Deleting template", zap.String("id", id))

	if id == "" {
		err := fmt.Errorf("template ID cannot be empty")
		s.logger.Error("Invalid template ID", zap.Error(err))
		return err
	}

	// Check if template exists
	_, err := s.repository.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("Template not found", zap.String("id", id), zap.Error(err))
		return fmt.Errorf("template not found: %w", err)
	}

	// Delete template
	if err := s.repository.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete template", zap.Error(err))
		return fmt.Errorf("failed to delete template: %w", err)
	}

	s.logger.Info("Template deleted successfully", zap.String("id", id))

	return nil
}

// toDTO converts a Template entity to a DTO
func (s *TemplateAppService) toDTO(template *entities.Template) *dtos.TemplateResponse {
	metadata := map[string]interface{}{
		"stack":     template.Stack().String(),
		"version":   template.Version(),
		"variables": template.Variables(),
	}

	return &dtos.TemplateResponse{
		ID:          template.ID(),
		Name:        template.Name(),
		Description: template.Description(),
		Content:     template.Content(),
		Metadata:    metadata,
		CreatedAt:   template.CreatedAt().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   template.UpdatedAt().Format("2006-01-02T15:04:05Z"),
	}
}
