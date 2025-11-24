package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vertikon/mcp-workforce-time/internal/services"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

var monitoringService *services.MonitoringAppService

// monitorCmd represents the monitor command
var monitorCmd = &cobra.Command{
	Use:   "monitor",
	Short: "Monitor system metrics and health",
	Long:  `Display system metrics, health status, and performance data`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if monitoringService == nil {
			return fmt.Errorf("monitoring service not initialized")
		}

		logger.Info("Monitoring system")

		// Get status
		status, err := monitoringService.GetStatus(cmd.Context())
		if err != nil {
			logger.Error("Failed to get status", zap.Error(err))
			return fmt.Errorf("failed to get status: %w", err)
		}

		// Format and display status
		statusJSON, _ := json.MarshalIndent(status, "", "  ")
		cmd.Printf("System Status:\n%s\n", string(statusJSON))
		return nil
	},
}

// monitorHealthCmd checks system health
var monitorHealthCmd = &cobra.Command{
	Use:   "health",
	Short: "Check system health",
	Long:  `Display detailed health check information`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if monitoringService == nil {
			return fmt.Errorf("monitoring service not initialized")
		}

		health, err := monitoringService.GetHealth(cmd.Context())
		if err != nil {
			logger.Error("Failed to get health", zap.Error(err))
			return fmt.Errorf("failed to get health: %w", err)
		}

		healthJSON, _ := json.MarshalIndent(health, "", "  ")
		cmd.Printf("System Health:\n%s\n", string(healthJSON))
		return nil
	},
}

// monitorMetricsCmd displays system metrics
var monitorMetricsCmd = &cobra.Command{
	Use:   "metrics",
	Short: "Display system metrics",
	Long:  `Display detailed system metrics`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if monitoringService == nil {
			return fmt.Errorf("monitoring service not initialized")
		}

		metrics, err := monitoringService.GetMetrics(cmd.Context())
		if err != nil {
			logger.Error("Failed to get metrics", zap.Error(err))
			return fmt.Errorf("failed to get metrics: %w", err)
		}

		metricsJSON, _ := json.MarshalIndent(metrics, "", "  ")
		cmd.Printf("System Metrics:\n%s\n", string(metricsJSON))
		return nil
	},
}

// Commands are registered in root.go init()

// SetMonitoringService sets the monitoring service
func SetMonitoringService(service *services.MonitoringAppService) {
	monitoringService = service
}
