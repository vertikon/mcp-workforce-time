package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
	"github.com/vertikon/mcp-workforce-time/internal/services"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

var mcpService *services.MCPAppService

// generateCmd represents the generate command
var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate a new MCP project",
	Long:  `Generate a new MCP project from a template`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if mcpService == nil {
			return fmt.Errorf("MCP service not initialized")
		}

		templateID, _ := cmd.Flags().GetString("template")
		outputPath, _ := cmd.Flags().GetString("output")

		if templateID == "" {
			return fmt.Errorf("template ID is required")
		}

		logger.Info("Generating MCP project",
			zap.String("template", templateID),
			zap.String("output", outputPath),
		)

		// Call service
		req := &dtos.GenerateMCPRequest{
			TemplateID: templateID,
			OutputPath: outputPath,
			Parameters: make(map[string]interface{}),
		}

		result, err := mcpService.GenerateMCP(cmd.Context(), req)
		if err != nil {
			logger.Error("Failed to generate MCP", zap.Error(err))
			return fmt.Errorf("generation failed: %w", err)
		}

		cmd.Printf("MCP project generation initiated\n")
		cmd.Printf("Job ID: %s\n", result.JobID)
		cmd.Printf("Status: %s\n", result.Status)
		return nil
	},
}

// Commands are registered in root.go init()

// SetMCPService sets the MCP service (for dependency injection)
func SetMCPService(service *services.MCPAppService) {
	mcpService = service
}
