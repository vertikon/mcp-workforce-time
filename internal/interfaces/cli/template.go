package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
	"github.com/vertikon/mcp-workforce-time/internal/services"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

var templateService *services.TemplateAppService

// templateCmd represents the template command
var templateCmd = &cobra.Command{
	Use:   "template",
	Short: "Manage templates",
	Long:  `List, create, update, and delete templates`,
}

// templateListCmd lists templates
var templateListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all templates",
	RunE: func(cmd *cobra.Command, args []string) error {
		if templateService == nil {
			return fmt.Errorf("template service not initialized")
		}

		logger.Info("Listing templates")

		// Call service
		templates, err := templateService.ListTemplates(cmd.Context())
		if err != nil {
			logger.Error("Failed to list templates", zap.Error(err))
			return fmt.Errorf("failed to list templates: %w", err)
		}

		if len(templates) == 0 {
			cmd.Println("No templates found")
			return nil
		}

		cmd.Println("Templates:")
		for _, t := range templates {
			cmd.Printf("  - %s (ID: %s)\n", t.Name, t.ID)
			if t.Description != "" {
				cmd.Printf("    %s\n", t.Description)
			}
		}
		return nil
	},
}

// templateCreateCmd creates a template
var templateCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new template",
	RunE: func(cmd *cobra.Command, args []string) error {
		if templateService == nil {
			return fmt.Errorf("template service not initialized")
		}

		name, _ := cmd.Flags().GetString("name")
		description, _ := cmd.Flags().GetString("description")
		content, _ := cmd.Flags().GetString("content")
		stack, _ := cmd.Flags().GetString("stack")

		if name == "" {
			return fmt.Errorf("name is required")
		}

		logger.Info("Creating template", zap.String("name", name))

		// Build metadata
		metadata := make(map[string]interface{})
		if stack != "" {
			metadata["stack"] = stack
		}

		// Call service
		req := &dtos.CreateTemplateRequest{
			Name:        name,
			Description: description,
			Content:     content,
			Metadata:    metadata,
		}

		template, err := templateService.CreateTemplate(cmd.Context(), req)
		if err != nil {
			logger.Error("Failed to create template", zap.Error(err))
			return fmt.Errorf("failed to create template: %w", err)
		}

		cmd.Printf("Template created successfully\n")
		cmd.Printf("ID: %s\n", template.ID)
		cmd.Printf("Name: %s\n", template.Name)
		return nil
	},
}

// Commands are registered in root.go init()

// SetTemplateService sets the template service
func SetTemplateService(service *services.TemplateAppService) {
	templateService = service
}
