// Package analyzers provides code quality analysis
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

// QualityIssue represents a quality issue found in code
type QualityIssue struct {
	Type      string    `json:"type"`     // "error", "warning", "info"
	Severity  string    `json:"severity"` // "high", "medium", "low"
	File      string    `json:"file"`
	Line      int       `json:"line"`
	Column    int       `json:"column"`
	Message   string    `json:"message"`
	Rule      string    `json:"rule"`
	Category  string    `json:"category"` // "naming", "complexity", "style", "best-practices"
	Timestamp time.Time `json:"timestamp"`
}

// QualityReport represents a quality analysis report
type QualityReport struct {
	ProjectPath string         `json:"project_path"`
	AnalyzedAt  time.Time      `json:"analyzed_at"`
	Duration    time.Duration  `json:"duration"`
	Summary     QualitySummary `json:"summary"`
	Issues      []QualityIssue `json:"issues"`
	Metrics     QualityMetrics `json:"metrics"`
}

// QualitySummary provides summary statistics
type QualitySummary struct {
	TotalFiles     int     `json:"total_files"`
	TotalIssues    int     `json:"total_issues"`
	Errors         int     `json:"errors"`
	Warnings       int     `json:"warnings"`
	Info           int     `json:"info"`
	HighSeverity   int     `json:"high_severity"`
	MediumSeverity int     `json:"medium_severity"`
	LowSeverity    int     `json:"low_severity"`
	QualityScore   float64 `json:"quality_score"` // 0-100
}

// QualityMetrics provides code quality metrics
type QualityMetrics struct {
	AverageCyclomaticComplexity float64 `json:"average_cyclomatic_complexity"`
	MaxCyclomaticComplexity     int     `json:"max_cyclomatic_complexity"`
	AverageFunctionLength       float64 `json:"average_function_length"`
	MaxFunctionLength           int     `json:"max_function_length"`
	TotalFunctions              int     `json:"total_functions"`
	TotalLines                  int     `json:"total_lines"`
	CommentRatio                float64 `json:"comment_ratio"`
	TestCoverage                float64 `json:"test_coverage"`
}

// QualityAnalyzer analyzes code quality
type QualityAnalyzer struct {
	logger *zap.Logger
	config *QualityConfig
}

// QualityConfig holds configuration for quality analysis
type QualityConfig struct {
	MaxCyclomaticComplexity int      `json:"max_cyclomatic_complexity"`
	MaxFunctionLength       int      `json:"max_function_length"`
	MinCommentRatio         float64  `json:"min_comment_ratio"`
	ExcludePaths            []string `json:"exclude_paths"`
	EnableComplexityCheck   bool     `json:"enable_complexity_check"`
	EnableStyleCheck        bool     `json:"enable_style_check"`
	EnableNamingCheck       bool     `json:"enable_naming_check"`
}

// DefaultQualityConfig returns default quality configuration
func DefaultQualityConfig() *QualityConfig {
	return &QualityConfig{
		MaxCyclomaticComplexity: 15,
		MaxFunctionLength:       100,
		MinCommentRatio:         0.2,
		ExcludePaths:            []string{".git", "vendor", "node_modules", ".crush"},
		EnableComplexityCheck:   true,
		EnableStyleCheck:        true,
		EnableNamingCheck:       true,
	}
}

// NewQualityAnalyzer creates a new quality analyzer
func NewQualityAnalyzer(config *QualityConfig) *QualityAnalyzer {
	if config == nil {
		config = DefaultQualityConfig()
	}

	return &QualityAnalyzer{
		logger: logger.Get(),
		config: config,
	}
}

// Analyze analyzes code quality in a directory
func (qa *QualityAnalyzer) Analyze(ctx context.Context, projectPath string) (*QualityReport, error) {
	startTime := time.Now()
	qa.logger.Info("Starting quality analysis", zap.String("path", projectPath))

	report := &QualityReport{
		ProjectPath: projectPath,
		AnalyzedAt:  startTime,
		Issues:      []QualityIssue{},
		Metrics:     QualityMetrics{},
	}

	// Walk through Go files
	var totalFiles, totalLines, totalFunctions int
	var complexitySum float64
	var maxComplexity int
	var functionLengthSum float64
	var maxFunctionLength int

	err := filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Check exclusions
		if qa.shouldExclude(path) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Only analyze .go files
		if !info.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			totalFiles++
			fileIssues, metrics := qa.analyzeFile(ctx, path)
			report.Issues = append(report.Issues, fileIssues...)

			// Aggregate metrics
			totalLines += metrics.TotalLines
			totalFunctions += metrics.TotalFunctions
			complexitySum += metrics.AverageCyclomaticComplexity * float64(metrics.TotalFunctions)
			if metrics.MaxCyclomaticComplexity > maxComplexity {
				maxComplexity = metrics.MaxCyclomaticComplexity
			}
			functionLengthSum += metrics.AverageFunctionLength * float64(metrics.TotalFunctions)
			if metrics.MaxFunctionLength > maxFunctionLength {
				maxFunctionLength = metrics.MaxFunctionLength
			}
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	// Calculate summary metrics
	if totalFunctions > 0 {
		report.Metrics.AverageCyclomaticComplexity = complexitySum / float64(totalFunctions)
		report.Metrics.AverageFunctionLength = functionLengthSum / float64(totalFunctions)
	}
	report.Metrics.MaxCyclomaticComplexity = maxComplexity
	report.Metrics.MaxFunctionLength = maxFunctionLength
	report.Metrics.TotalFunctions = totalFunctions
	report.Metrics.TotalLines = totalLines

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

	// Calculate quality score (0-100)
	report.Summary.QualityScore = qa.calculateQualityScore(report)

	report.Duration = time.Since(startTime)
	qa.logger.Info("Quality analysis completed",
		zap.Int("files", totalFiles),
		zap.Int("issues", len(report.Issues)),
		zap.Float64("quality_score", report.Summary.QualityScore),
		zap.Duration("duration", report.Duration))

	return report, nil
}

// analyzeFile analyzes a single Go file
func (qa *QualityAnalyzer) analyzeFile(ctx context.Context, filePath string) ([]QualityIssue, QualityMetrics) {
	issues := []QualityIssue{}
	metrics := QualityMetrics{}

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		qa.logger.Warn("Failed to parse file", zap.String("file", filePath), zap.Error(err))
		return issues, metrics
	}

	// Count lines
	metrics.TotalLines = fset.File(node.Pos()).LineCount()

	// Analyze AST
	ast.Inspect(node, func(n ast.Node) bool {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			metrics.TotalFunctions++
			funcIssues, funcMetrics := qa.analyzeFunction(fset, filePath, fn)
			issues = append(issues, funcIssues...)

			if funcMetrics.CyclomaticComplexity > metrics.MaxCyclomaticComplexity {
				metrics.MaxCyclomaticComplexity = funcMetrics.CyclomaticComplexity
			}
			if funcMetrics.FunctionLength > metrics.MaxFunctionLength {
				metrics.MaxFunctionLength = funcMetrics.FunctionLength
			}
		}
		return true
	})

	// Calculate averages
	if metrics.TotalFunctions > 0 {
		// This is simplified - would need to track all complexities
		metrics.AverageCyclomaticComplexity = float64(metrics.MaxCyclomaticComplexity)
		metrics.AverageFunctionLength = float64(metrics.MaxFunctionLength)
	}

	return issues, metrics
}

// analyzeFunction analyzes a function
func (qa *QualityAnalyzer) analyzeFunction(fset *token.FileSet, filePath string, fn *ast.FuncDecl) ([]QualityIssue, struct {
	CyclomaticComplexity int
	FunctionLength       int
}) {
	issues := []QualityIssue{}
	metrics := struct {
		CyclomaticComplexity int
		FunctionLength       int
	}{}

	// Calculate cyclomatic complexity
	if qa.config.EnableComplexityCheck {
		complexity := qa.calculateComplexity(fn)
		metrics.CyclomaticComplexity = complexity

		if complexity > qa.config.MaxCyclomaticComplexity {
			issues = append(issues, QualityIssue{
				Type:     "warning",
				Severity: "medium",
				File:     filePath,
				Line:     fset.Position(fn.Pos()).Line,
				Message:  fmt.Sprintf("Function '%s' has high cyclomatic complexity (%d > %d)", fn.Name.Name, complexity, qa.config.MaxCyclomaticComplexity),
				Rule:     "cyclomatic-complexity",
				Category: "complexity",
			})
		}
	}

	// Calculate function length
	if fn.Body != nil {
		start := fset.Position(fn.Body.Pos()).Line
		end := fset.Position(fn.Body.End()).Line
		metrics.FunctionLength = end - start + 1

		if metrics.FunctionLength > qa.config.MaxFunctionLength {
			issues = append(issues, QualityIssue{
				Type:     "warning",
				Severity: "medium",
				File:     filePath,
				Line:     start,
				Message:  fmt.Sprintf("Function '%s' is too long (%d lines > %d)", fn.Name.Name, metrics.FunctionLength, qa.config.MaxFunctionLength),
				Rule:     "function-length",
				Category: "complexity",
			})
		}
	}

	// Check naming conventions
	if qa.config.EnableNamingCheck {
		if !qa.isValidFunctionName(fn.Name.Name) {
			issues = append(issues, QualityIssue{
				Type:     "info",
				Severity: "low",
				File:     filePath,
				Line:     fset.Position(fn.Pos()).Line,
				Message:  fmt.Sprintf("Function '%s' does not follow Go naming conventions", fn.Name.Name),
				Rule:     "naming-convention",
				Category: "naming",
			})
		}
	}

	return issues, metrics
}

// calculateComplexity calculates cyclomatic complexity
func (qa *QualityAnalyzer) calculateComplexity(fn *ast.FuncDecl) int {
	complexity := 1 // Base complexity

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			complexity++
		case *ast.BinaryExpr:
			// Check for logical operators
			if be, ok := n.(*ast.BinaryExpr); ok {
				if be.Op.String() == "||" || be.Op.String() == "&&" {
					complexity++
				}
			}
		}
		return true
	})

	return complexity
}

// isValidFunctionName checks if function name follows Go conventions
func (qa *QualityAnalyzer) isValidFunctionName(name string) bool {
	if name == "" {
		return false
	}
	// Exported functions should start with uppercase
	// Unexported should start with lowercase
	first := name[0]
	return (first >= 'A' && first <= 'Z') || (first >= 'a' && first <= 'z')
}

// shouldExclude checks if path should be excluded
func (qa *QualityAnalyzer) shouldExclude(path string) bool {
	for _, exclude := range qa.config.ExcludePaths {
		if strings.Contains(path, exclude) {
			return true
		}
	}
	return false
}

// calculateQualityScore calculates quality score (0-100)
func (qa *QualityAnalyzer) calculateQualityScore(report *QualityReport) float64 {
	if report.Summary.TotalFiles == 0 {
		return 100.0
	}

	score := 100.0

	// Deduct points for issues
	score -= float64(report.Summary.Errors) * 5.0
	score -= float64(report.Summary.Warnings) * 2.0
	score -= float64(report.Summary.Info) * 0.5

	// Deduct points for high complexity
	if report.Metrics.AverageCyclomaticComplexity > float64(qa.config.MaxCyclomaticComplexity) {
		score -= 10.0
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
