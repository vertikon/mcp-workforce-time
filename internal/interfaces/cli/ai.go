package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
	"github.com/vertikon/mcp-workforce-time/internal/services"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

var aiService *services.AIAppService

// aiCmd represents the ai command
var aiCmd = &cobra.Command{
	Use:   "ai",
	Short: "AI assistance commands",
	Long:  `Interact with AI models for assistance`,
}

// aiChatCmd performs chat
var aiChatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Chat with AI",
	RunE: func(cmd *cobra.Command, args []string) error {
		if aiService == nil {
			return fmt.Errorf("AI service not initialized")
		}

		message, _ := cmd.Flags().GetString("message")
		model, _ := cmd.Flags().GetString("model")
		temperature, _ := cmd.Flags().GetFloat64("temperature")

		if message == "" {
			return fmt.Errorf("message is required")
		}

		logger.Info("AI chat", zap.String("message", message))

		// Call service
		req := &dtos.ChatRequest{
			Message:     message,
			Model:       model,
			Temperature: temperature,
			Context:     []string{},
			Metadata:    make(map[string]interface{}),
		}

		response, err := aiService.Chat(cmd.Context(), req)
		if err != nil {
			logger.Error("AI chat failed", zap.Error(err))
			return fmt.Errorf("chat failed: %w", err)
		}

		cmd.Printf("AI Response:\n%s\n", response.Response)
		if response.Tokens > 0 {
			cmd.Printf("Tokens used: %d\n", response.Tokens)
		}
		return nil
	},
}

// Commands are registered in root.go init()

// SetAIService sets the AI service
func SetAIService(service *services.AIAppService) {
	aiService = service
}
