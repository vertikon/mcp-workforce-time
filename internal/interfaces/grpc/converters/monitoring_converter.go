package converters

import (
	monitoringv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/monitoring/v1"
)

// ToProtoGetMetricsResponse converts map response to protobuf
func ToProtoGetMetricsResponse(data map[string]interface{}) *monitoringv1.GetMetricsResponse {
	if data == nil {
		return &monitoringv1.GetMetricsResponse{}
	}

	resp := &monitoringv1.GetMetricsResponse{}

	// Timestamp
	if ts, ok := data["timestamp"].(string); ok {
		resp.Timestamp = ts
	}

	// System metrics
	if system, ok := data["system"].(map[string]interface{}); ok {
		resp.System = &monitoringv1.SystemMetrics{}
		if goroutines, ok := system["goroutines"].(int); ok {
			resp.System.Goroutines = int32(goroutines)
		}
		if cpuCores, ok := system["cpu_cores"].(int); ok {
			resp.System.CpuCores = int32(cpuCores)
		}
	}

	// Memory metrics
	if memory, ok := data["memory"].(map[string]interface{}); ok {
		resp.Memory = &monitoringv1.MemoryMetrics{}
		if allocBytes, ok := memory["alloc_bytes"].(uint64); ok {
			resp.Memory.AllocBytes = allocBytes
		}
		if allocMB, ok := memory["alloc_mb"].(float64); ok {
			resp.Memory.AllocMb = allocMB
		}
		if totalAllocBytes, ok := memory["total_alloc_bytes"].(uint64); ok {
			resp.Memory.TotalAllocBytes = totalAllocBytes
		}
		if totalAllocMB, ok := memory["total_alloc_mb"].(float64); ok {
			resp.Memory.TotalAllocMb = totalAllocMB
		}
		if sysBytes, ok := memory["sys_bytes"].(uint64); ok {
			resp.Memory.SysBytes = sysBytes
		}
		if sysMB, ok := memory["sys_mb"].(float64); ok {
			resp.Memory.SysMb = sysMB
		}
		if numGC, ok := memory["num_gc"].(uint32); ok {
			resp.Memory.NumGc = numGC
		}
		if heapAllocBytes, ok := memory["heap_alloc_bytes"].(uint64); ok {
			resp.Memory.HeapAllocBytes = heapAllocBytes
		}
		if heapAllocMB, ok := memory["heap_alloc_mb"].(float64); ok {
			resp.Memory.HeapAllocMb = heapAllocMB
		}
		if heapObjects, ok := memory["heap_objects"].(uint64); ok {
			resp.Memory.HeapObjects = heapObjects
		}
	}

	// GC metrics
	if gc, ok := data["gc"].(map[string]interface{}); ok {
		resp.Gc = &monitoringv1.GCMetrics{}
		if numGC, ok := gc["num_gc"].(uint32); ok {
			resp.Gc.NumGc = numGC
		}
		if pauseTotalNs, ok := gc["pause_total_ns"].(uint64); ok {
			resp.Gc.PauseTotalNs = pauseTotalNs
		}
		if pauseTotalMs, ok := gc["pause_total_ms"].(float64); ok {
			resp.Gc.PauseTotalMs = pauseTotalMs
		}
	}

	// Application metrics
	if app, ok := data["application"].(map[string]interface{}); ok {
		resp.Application = make(map[string]string)
		for k, v := range app {
			if str, ok := v.(string); ok {
				resp.Application[k] = str
			}
		}
	}

	return resp
}

// ToProtoGetHealthResponse converts map response to protobuf
func ToProtoGetHealthResponse(data map[string]interface{}) *monitoringv1.GetHealthResponse {
	if data == nil {
		return &monitoringv1.GetHealthResponse{}
	}

	resp := &monitoringv1.GetHealthResponse{}

	if status, ok := data["status"].(string); ok {
		resp.Status = status
	}
	if timestamp, ok := data["timestamp"].(string); ok {
		resp.Timestamp = timestamp
	}
	if uptime, ok := data["uptime"].(string); ok {
		resp.Uptime = uptime
	}
	if lastUpdate, ok := data["last_update"].(string); ok {
		resp.LastUpdate = lastUpdate
	}

	// Components health
	if components, ok := data["components"].(map[string]interface{}); ok {
		resp.Components = &monitoringv1.ComponentsHealth{}
		if total, ok := components["total"].(int); ok {
			resp.Components.Total = int32(total)
		}
		if healthy, ok := components["healthy"].(int); ok {
			resp.Components.Healthy = int32(healthy)
		}
		if degraded, ok := components["degraded"].(int); ok {
			resp.Components.Degraded = int32(degraded)
		}
		if unhealthy, ok := components["unhealthy"].(int); ok {
			resp.Components.Unhealthy = int32(unhealthy)
		}
	}

	// Component details
	if details, ok := data["component_details"].(map[string]interface{}); ok {
		resp.ComponentDetails = make(map[string]*monitoringv1.ComponentDetail)
		for k, v := range details {
			if detailMap, ok := v.(map[string]interface{}); ok {
				detail := &monitoringv1.ComponentDetail{}
				if status, ok := detailMap["status"].(string); ok {
					detail.Status = status
				}
				if lastCheck, ok := detailMap["last_check"].(string); ok {
					detail.LastCheck = lastCheck
				}
				resp.ComponentDetails[k] = detail
			}
		}
	}

	return resp
}

// ToProtoGetStatusResponse converts map response to protobuf
func ToProtoGetStatusResponse(data map[string]interface{}) *monitoringv1.GetStatusResponse {
	if data == nil {
		return &monitoringv1.GetStatusResponse{}
	}

	resp := &monitoringv1.GetStatusResponse{}

	if status, ok := data["status"].(string); ok {
		resp.Status = status
	}
	if timestamp, ok := data["timestamp"].(string); ok {
		resp.Timestamp = timestamp
	}
	if uptime, ok := data["uptime"].(string); ok {
		resp.Uptime = uptime
	}
	if version, ok := data["version"].(string); ok {
		resp.Version = version
	}
	if health, ok := data["health"].(string); ok {
		resp.Health = health
	}

	// System info
	if system, ok := data["system"].(map[string]interface{}); ok {
		resp.System = &monitoringv1.SystemInfo{}
		if goroutines, ok := system["goroutines"].(int); ok {
			resp.System.Goroutines = int32(goroutines)
		}
		if cpuCores, ok := system["cpu_cores"].(int); ok {
			resp.System.CpuCores = int32(cpuCores)
		}
		if goVersion, ok := system["go_version"].(string); ok {
			resp.System.GoVersion = goVersion
		}
	}

	return resp
}
