package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/vertikon/mcp-workforce-time/internal/interfaces/cli/analytics"
	"github.com/vertikon/mcp-workforce-time/internal/interfaces/cli/ci"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

var (
	// Version is set at build time
	Version = "dev"
	// BuildDate is set at build time
	BuildDate = "unknown"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "hulk",
	Short: "MCP-Hulk CLI - Generate and manage MCP projects",
	Long: `MCP-Hulk is a powerful CLI tool for generating and managing
Model Context Protocol (MCP) projects.`,
	Version: fmt.Sprintf("%s (built %s)", Version, BuildDate),
}

// Execute adds all child commands to the root command and sets flags appropriately
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		logger.Error("Command execution failed", zap.Error(err))
		os.Exit(1)
	}
}

// init initializes the CLI and registers all commands
func init() {
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().String("config", "", "config file (default is $HOME/.hulk/config.yaml)")

	// Add subcommand groups
	rootCmd.AddCommand(analytics.AnalyticsCmd)
	rootCmd.AddCommand(ci.CICmd)

	// Register individual commands
	registerCommands()
}

// registerCommands registers all CLI commands
func registerCommands() {
	// AI commands
	rootCmd.AddCommand(aiCmd)
	aiCmd.AddCommand(aiChatCmd)
	aiChatCmd.Flags().StringP("message", "m", "", "Message to send")
	aiChatCmd.Flags().String("model", "", "AI model to use (default: gpt-3.5-turbo)")
	aiChatCmd.Flags().Float64("temperature", 0.7, "Temperature for generation")
	aiChatCmd.MarkFlagRequired("message")

	// Generate command
	rootCmd.AddCommand(generateCmd)
	generateCmd.Flags().StringP("template", "t", "", "Template ID to use")
	generateCmd.Flags().StringP("output", "o", ".", "Output directory")
	generateCmd.MarkFlagRequired("template")

	// Monitor commands
	rootCmd.AddCommand(monitorCmd)
	monitorCmd.AddCommand(monitorHealthCmd)
	monitorCmd.AddCommand(monitorMetricsCmd)

	// State command
	rootCmd.AddCommand(stateCmd)

	// Template commands
	rootCmd.AddCommand(templateCmd)
	templateCmd.AddCommand(templateListCmd)
	templateCmd.AddCommand(templateCreateCmd)
	templateCreateCmd.Flags().StringP("name", "n", "", "Template name")
	templateCreateCmd.Flags().StringP("description", "d", "", "Template description")
	templateCreateCmd.Flags().StringP("content", "c", "", "Template content")
	templateCreateCmd.Flags().StringP("stack", "s", "go-premium", "Stack type")
	templateCreateCmd.MarkFlagRequired("name")

	// Version command
	rootCmd.AddCommand(versionCmd)
}

// GetRootCmd returns the root command (for testing)
func GetRootCmd() *cobra.Command {
	return rootCmd
}
