// Package analyzers provides performance analysis
package analyzers

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// PerformanceIssue represents a performance issue found in code
type PerformanceIssue struct {
	Type      string    `json:"type"`     // "error", "warning", "info"
	Severity  string    `json:"severity"` // "high", "medium", "low"
	File      string    `json:"file"`
	Line      int       `json:"line"`
	Column    int       `json:"column"`
	Message   string    `json:"message"`
	Rule      string    `json:"rule"`
	Category  string    `json:"category"` // "memory", "cpu", "io", "concurrency"
	Timestamp time.Time `json:"timestamp"`
}

// PerformanceReport represents a performance analysis report
type PerformanceReport struct {
	ProjectPath string             `json:"project_path"`
	AnalyzedAt  time.Time          `json:"analyzed_at"`
	Duration    time.Duration      `json:"duration"`
	Summary     PerformanceSummary `json:"summary"`
	Issues      []PerformanceIssue `json:"issues"`
	Metrics     PerformanceMetrics `json:"metrics"`
}

// PerformanceSummary provides summary statistics
type PerformanceSummary struct {
	TotalFiles       int     `json:"total_files"`
	TotalIssues      int     `json:"total_issues"`
	Errors           int     `json:"errors"`
	Warnings         int     `json:"warnings"`
	Info             int     `json:"info"`
	HighSeverity     int     `json:"high_severity"`
	MediumSeverity   int     `json:"medium_severity"`
	LowSeverity      int     `json:"low_severity"`
	PerformanceScore float64 `json:"performance_score"` // 0-100
}

// PerformanceMetrics provides performance metrics
type PerformanceMetrics struct {
	TotalGoroutines           int      `json:"total_goroutines"`
	TotalChannels             int      `json:"total_channels"`
	TotalMutexes              int      `json:"total_mutexes"`
	TotalDeferStatements      int      `json:"total_defer_statements"`
	TotalAllocations          int      `json:"total_allocations"`
	AverageFunctionComplexity float64  `json:"average_function_complexity"`
	PotentialBottlenecks      []string `json:"potential_bottlenecks"`
}

// PerformanceAnalyzer analyzes code performance
type PerformanceAnalyzer struct {
	logger *zap.Logger
	config *PerformanceConfig
}

// PerformanceConfig holds configuration for performance analysis
type PerformanceConfig struct {
	ExcludePaths           []string `json:"exclude_paths"`
	EnableMemoryCheck      bool     `json:"enable_memory_check"`
	EnableConcurrencyCheck bool     `json:"enable_concurrency_check"`
	EnableIOCheck          bool     `json:"enable_io_check"`
	MaxGoroutinesPerFile   int      `json:"max_goroutines_per_file"`
	WarnOnDeferInLoop      bool     `json:"warn_on_defer_in_loop"`
}

// DefaultPerformanceConfig returns default performance configuration
func DefaultPerformanceConfig() *PerformanceConfig {
	return &PerformanceConfig{
		ExcludePaths:           []string{".git", "vendor", "node_modules", ".crush"},
		EnableMemoryCheck:      true,
		EnableConcurrencyCheck: true,
		EnableIOCheck:          true,
		MaxGoroutinesPerFile:   50,
		WarnOnDeferInLoop:      true,
	}
}

// NewPerformanceAnalyzer creates a new performance analyzer
func NewPerformanceAnalyzer(config *PerformanceConfig) *PerformanceAnalyzer {
	if config == nil {
		config = DefaultPerformanceConfig()
	}

	return &PerformanceAnalyzer{
		logger: logger.Get(),
		config: config,
	}
}

// Analyze analyzes performance in a directory
func (pa *PerformanceAnalyzer) Analyze(ctx context.Context, projectPath string) (*PerformanceReport, error) {
	startTime := time.Now()
	pa.logger.Info("Starting performance analysis", zap.String("path", projectPath))

	report := &PerformanceReport{
		ProjectPath: projectPath,
		AnalyzedAt:  startTime,
		Issues:      []PerformanceIssue{},
		Metrics:     PerformanceMetrics{},
	}

	// Walk through Go files
	var totalFiles int

	err := filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Check exclusions
		if pa.shouldExclude(path) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Only analyze .go files
		if !info.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			totalFiles++
			fileIssues, metrics := pa.analyzeFile(ctx, path)
			report.Issues = append(report.Issues, fileIssues...)

			// Aggregate metrics
			report.Metrics.TotalGoroutines += metrics.TotalGoroutines
			report.Metrics.TotalChannels += metrics.TotalChannels
			report.Metrics.TotalMutexes += metrics.TotalMutexes
			report.Metrics.TotalDeferStatements += metrics.TotalDeferStatements
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	// Calculate summary
	report.Summary.TotalFiles = totalFiles
	report.Summary.TotalIssues = len(report.Issues)
	for _, issue := range report.Issues {
		switch issue.Type {
		case "error":
			report.Summary.Errors++
		case "warning":
			report.Summary.Warnings++
		case "info":
			report.Summary.Info++
		}
		switch issue.Severity {
		case "high":
			report.Summary.HighSeverity++
		case "medium":
			report.Summary.MediumSeverity++
		case "low":
			report.Summary.LowSeverity++
		}
	}

	// Calculate performance score
	report.Summary.PerformanceScore = pa.calculatePerformanceScore(report)

	report.Duration = time.Since(startTime)
	pa.logger.Info("Performance analysis completed",
		zap.Int("files", totalFiles),
		zap.Int("issues", len(report.Issues)),
		zap.Float64("performance_score", report.Summary.PerformanceScore),
		zap.Duration("duration", report.Duration))

	return report, nil
}

// analyzeFile analyzes a single Go file
func (pa *PerformanceAnalyzer) analyzeFile(ctx context.Context, filePath string) ([]PerformanceIssue, struct {
	TotalGoroutines      int
	TotalChannels        int
	TotalMutexes         int
	TotalDeferStatements int
}) {
	issues := []PerformanceIssue{}
	metrics := struct {
		TotalGoroutines      int
		TotalChannels        int
		TotalMutexes         int
		TotalDeferStatements int
	}{}

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		pa.logger.Warn("Failed to parse file", zap.String("file", filePath), zap.Error(err))
		return issues, metrics
	}

	// Analyze AST
	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GoStmt:
			metrics.TotalGoroutines++
			if pa.config.EnableConcurrencyCheck {
				issues = append(issues, PerformanceIssue{
					Type:     "info",
					Severity: "low",
					File:     filePath,
					Line:     fset.Position(x.Pos()).Line,
					Message:  "Goroutine detected - ensure proper cleanup",
					Rule:     "goroutine-detection",
					Category: "concurrency",
				})
			}

		case *ast.UnaryExpr:
			if x.Op == token.ARROW {
				metrics.TotalChannels++
				if pa.config.EnableConcurrencyCheck {
					issues = append(issues, PerformanceIssue{
						Type:     "info",
						Severity: "low",
						File:     filePath,
						Line:     fset.Position(x.Pos()).Line,
						Message:  "Channel operation detected - check for potential deadlocks",
						Rule:     "channel-detection",
						Category: "concurrency",
					})
				}
			}

		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				if ident, ok := sel.X.(*ast.Ident); ok {
					// Check for mutex operations
					if ident.Name == "sync" || strings.Contains(ident.Name, "Mutex") || strings.Contains(ident.Name, "RWMutex") {
						metrics.TotalMutexes++
						if pa.config.EnableConcurrencyCheck {
							issues = append(issues, PerformanceIssue{
								Type:     "warning",
								Severity: "medium",
								File:     filePath,
								Line:     fset.Position(x.Pos()).Line,
								Message:  "Mutex operation detected - ensure proper locking strategy",
								Rule:     "mutex-detection",
								Category: "concurrency",
							})
						}
					}

					// Check for defer in loops
					if sel.Sel.Name == "defer" && pa.config.WarnOnDeferInLoop {
						// Check if we're in a loop
						if pa.isInLoop(x) {
							metrics.TotalDeferStatements++
							issues = append(issues, PerformanceIssue{
								Type:     "warning",
								Severity: "high",
								File:     filePath,
								Line:     fset.Position(x.Pos()).Line,
								Message:  "Defer statement in loop can cause memory leaks",
								Rule:     "defer-in-loop",
								Category: "memory",
							})
						} else {
							metrics.TotalDeferStatements++
						}
					}
				}
			}

			// Check for potential memory issues
			if pa.config.EnableMemoryCheck {
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
					if sel.Sel.Name == "Append" || sel.Sel.Name == "Make" {
						issues = append(issues, PerformanceIssue{
							Type:     "info",
							Severity: "low",
							File:     filePath,
							Line:     fset.Position(x.Pos()).Line,
							Message:  "Memory allocation detected - consider pre-allocation for large slices",
							Rule:     "memory-allocation",
							Category: "memory",
						})
					}
				}
			}

			// Check for I/O operations
			if pa.config.EnableIOCheck {
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
					ioMethods := []string{"Read", "Write", "ReadFile", "WriteFile", "Open", "Create"}
					for _, method := range ioMethods {
						if sel.Sel.Name == method {
							issues = append(issues, PerformanceIssue{
								Type:     "warning",
								Severity: "medium",
								File:     filePath,
								Line:     fset.Position(x.Pos()).Line,
								Message:  fmt.Sprintf("I/O operation detected (%s) - consider buffering or async operations", method),
								Rule:     "io-operation",
								Category: "io",
							})
						}
					}
				}
			}
		}
		return true
	})

	// Check goroutine count
	if metrics.TotalGoroutines > pa.config.MaxGoroutinesPerFile {
		issues = append(issues, PerformanceIssue{
			Type:     "warning",
			Severity: "high",
			File:     filePath,
			Message:  fmt.Sprintf("High number of goroutines (%d) - consider using worker pools", metrics.TotalGoroutines),
			Rule:     "too-many-goroutines",
			Category: "concurrency",
		})
	}

	return issues, metrics
}

// isInLoop checks if a node is inside a loop
func (pa *PerformanceAnalyzer) isInLoop(node ast.Node) bool {
	// Simplified check - would need proper AST traversal
	// This is a placeholder for more sophisticated analysis
	return false
}

// shouldExclude checks if path should be excluded
func (pa *PerformanceAnalyzer) shouldExclude(path string) bool {
	for _, exclude := range pa.config.ExcludePaths {
		if strings.Contains(path, exclude) {
			return true
		}
	}
	return false
}

// calculatePerformanceScore calculates performance score (0-100)
func (pa *PerformanceAnalyzer) calculatePerformanceScore(report *PerformanceReport) float64 {
	score := 100.0

	// Deduct points for issues
	score -= float64(report.Summary.Errors) * 10.0
	score -= float64(report.Summary.Warnings) * 5.0
	score -= float64(report.Summary.Info) * 1.0

	// Deduct points for high goroutine count
	if report.Metrics.TotalGoroutines > pa.config.MaxGoroutinesPerFile*10 {
		score -= 10.0
	}

	// Deduct points for many mutexes (potential contention)
	if report.Metrics.TotalMutexes > 100 {
		score -= 5.0
	}

	// Ensure score is between 0 and 100
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return score
}
