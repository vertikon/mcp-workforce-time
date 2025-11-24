package services

import (
	"context"
	"runtime"
	"time"

	"github.com/vertikon/mcp-workforce-time/internal/monitoring/health"
	"github.com/vertikon/mcp-workforce-time/internal/monitoring/observability"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// MonitoringAppService provides application-level monitoring services
type MonitoringAppService struct {
	healthMonitor    *health.HealthMonitor
	metricsCollector *observability.MetricsCollector
	logger           *zap.Logger
}

// NewMonitoringAppService creates a new monitoring app service
func NewMonitoringAppService(
	healthMonitor *health.HealthMonitor,
	metricsCollector *observability.MetricsCollector,
) *MonitoringAppService {
	return &MonitoringAppService{
		healthMonitor:    healthMonitor,
		metricsCollector: metricsCollector,
		logger:           logger.WithContext(context.Background()),
	}
}

// GetMetrics retrieves system metrics
func (s *MonitoringAppService) GetMetrics(ctx context.Context) (map[string]interface{}, error) {
	s.logger.Info("Getting metrics")

	// Get runtime metrics
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	metrics := map[string]interface{}{
		"timestamp": time.Now().Format(time.RFC3339),
		"system": map[string]interface{}{
			"goroutines": runtime.NumGoroutine(),
			"cpu_cores":  runtime.NumCPU(),
		},
		"memory": map[string]interface{}{
			"alloc_bytes":       m.Alloc,
			"alloc_mb":          float64(m.Alloc) / 1024 / 1024,
			"total_alloc_bytes": m.TotalAlloc,
			"total_alloc_mb":    float64(m.TotalAlloc) / 1024 / 1024,
			"sys_bytes":         m.Sys,
			"sys_mb":            float64(m.Sys) / 1024 / 1024,
			"num_gc":            m.NumGC,
			"heap_alloc_bytes":  m.HeapAlloc,
			"heap_alloc_mb":     float64(m.HeapAlloc) / 1024 / 1024,
			"heap_objects":      m.HeapObjects,
		},
		"gc": map[string]interface{}{
			"num_gc":         m.NumGC,
			"pause_total_ns": m.PauseTotalNs,
			"pause_total_ms": float64(m.PauseTotalNs) / 1000000,
		},
	}

	// If metrics collector is available, get application-specific metrics
	if s.metricsCollector != nil {
		appMetrics := s.getApplicationMetrics(ctx)
		metrics["application"] = appMetrics
	}

	s.logger.Info("Metrics retrieved successfully")

	return metrics, nil
}

// GetHealth checks system health
func (s *MonitoringAppService) GetHealth(ctx context.Context) (map[string]interface{}, error) {
	s.logger.Info("Checking health")

	// Basic health check
	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"uptime":    time.Since(startTime).String(),
	}

	// If health monitor is available, get detailed health
	if s.healthMonitor != nil {
		stats := s.healthMonitor.GetHealthStats()

		health["status"] = string(stats.OverallStatus)
		health["components"] = map[string]interface{}{
			"total":     stats.TotalComponents,
			"healthy":   stats.HealthyComponents,
			"degraded":  stats.DegradedComponents,
			"unhealthy": stats.UnhealthyComponents,
		}
		health["last_update"] = stats.LastUpdate.Format(time.RFC3339)

		// Include component details
		componentDetails := make(map[string]interface{})
		for name, comp := range stats.Components {
			componentDetails[name] = map[string]interface{}{
				"status":     string(comp.Status),
				"last_check": comp.LastCheck.Format(time.RFC3339),
			}
		}
		health["component_details"] = componentDetails
	}

	s.logger.Info("Health check completed", zap.String("status", health["status"].(string)))

	return health, nil
}

// GetStatus gets system status
func (s *MonitoringAppService) GetStatus(ctx context.Context) (map[string]interface{}, error) {
	s.logger.Info("Getting status")

	status := map[string]interface{}{
		"status":    "operational",
		"timestamp": time.Now().Format(time.RFC3339),
		"uptime":    time.Since(startTime).String(),
		"version":   "1.0.0", // TODO: Get from build info
	}

	// Get basic system info
	status["system"] = map[string]interface{}{
		"goroutines": runtime.NumGoroutine(),
		"cpu_cores":  runtime.NumCPU(),
		"go_version": runtime.Version(),
	}

	// Get health status if available
	if s.healthMonitor != nil {
		stats := s.healthMonitor.GetHealthStats()
		status["health"] = string(stats.OverallStatus)
	}

	s.logger.Info("Status retrieved successfully")

	return status, nil
}

// getApplicationMetrics returns application-specific metrics
func (s *MonitoringAppService) getApplicationMetrics(ctx context.Context) map[string]interface{} {
	// In a real implementation, this would:
	// 1. Get metrics from the metrics collector
	// 2. Aggregate and format them
	// 3. Return structured metrics data

	return map[string]interface{}{
		"http_requests_total": 0,
		"active_connections":  0,
		"cache_hits":          0,
		"cache_misses":        0,
		"database_queries":    0,
	}
}

// startTime tracks when the service started
var startTime = time.Now()
