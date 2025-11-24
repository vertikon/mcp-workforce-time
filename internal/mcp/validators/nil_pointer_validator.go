package validators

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

// NilPointerValidator detects potential nil pointer dereferences
type NilPointerValidator struct {
	logger *zap.Logger
}

// NewNilPointerValidator creates a new nil pointer validator
func NewNilPointerValidator() *NilPointerValidator {
	return &NilPointerValidator{
		logger: logger.Get(),
	}
}

// NilPointerIssue represents a detected nil pointer issue
type NilPointerIssue struct {
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
	Expression  string `json:"expression"`
	Description string `json:"description"`
	Severity    string `json:"severity"` // "critical", "warning"
}

// Validate scans the project for potential nil pointer issues
func (npv *NilPointerValidator) Validate(ctx context.Context, projectPath string) ([]NilPointerIssue, error) {
	startTime := time.Now()
	npv.logger.Info("Starting nil pointer validation",
		zap.String("path", projectPath))

	issues := make([]NilPointerIssue, 0)

	// Walk through all Go files
	err := filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Continue on error
		}

		// Skip vendor, test files, and generated files
		if strings.Contains(path, "vendor") ||
			strings.Contains(path, ".git") ||
			strings.Contains(path, "node_modules") ||
			strings.HasSuffix(path, "_test.go") ||
			strings.Contains(path, "docs") {
			return nil
		}

		// Only process .go files
		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		// Parse Go file
		fset := token.NewFileSet()
		node, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			// Skip files with parse errors
			return nil
		}

		// Detect potential nil pointer issues
		fileIssues := npv.detectNilPointerIssues(fset, node, path)
		issues = append(issues, fileIssues...)

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk project: %w", err)
	}

	duration := time.Since(startTime)
	npv.logger.Info("Nil pointer validation completed",
		zap.String("path", projectPath),
		zap.Int("issues", len(issues)),
		zap.Duration("duration", duration))

	return issues, nil
}

// detectNilPointerIssues detects nil pointer issues in a single file
func (npv *NilPointerValidator) detectNilPointerIssues(fset *token.FileSet, node *ast.File, filePath string) []NilPointerIssue {
	issues := make([]NilPointerIssue, 0)

	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IndexExpr:
			// Check for potential nil map access: m[key] where m might be nil
			if ident, ok := x.X.(*ast.Ident); ok {
				if ident.Obj != nil && ident.Obj.Kind == ast.Var {
					// This is a simplified check - in production, use proper type analysis
					issues = append(issues, NilPointerIssue{
						File:        filePath,
						Line:        fset.Position(x.Pos()).Line,
						Column:      fset.Position(x.Pos()).Column,
						Expression:  fmt.Sprintf("%s[...]", ident.Name),
						Description: fmt.Sprintf("Potencial acesso a map/array nil: %s", ident.Name),
						Severity:    "warning",
					})
				}
			}

		case *ast.SelectorExpr:
			// Check for potential nil pointer field access: obj.field
			if ident, ok := x.X.(*ast.Ident); ok {
				if ident.Name != "nil" && ident.Obj != nil {
					// Check if this is a pointer type (simplified)
					issues = append(issues, NilPointerIssue{
						File:        filePath,
						Line:        fset.Position(x.Pos()).Line,
						Column:      fset.Position(x.Pos()).Column,
						Expression:  fmt.Sprintf("%s.%s", ident.Name, x.Sel.Name),
						Description: fmt.Sprintf("Potencial dereferência de ponteiro nil: %s.%s", ident.Name, x.Sel.Name),
						Severity:    "warning",
					})
				}
			}

		case *ast.TypeAssertExpr:
			// Check for type assertion without ok check: val.(Type)
			if ident, ok := x.Type.(*ast.Ident); ok && ident != nil {
				if !ident.IsExported() {
					// Look for surrounding if statement with ok check
					// This is simplified - proper implementation would check parent nodes
				}
			}

		case *ast.CallExpr:
			// Check for method call on potentially nil pointer: obj.Method()
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				if ident, ok := sel.X.(*ast.Ident); ok {
					if ident.Name != "nil" {
						issues = append(issues, NilPointerIssue{
							File:        filePath,
							Line:        fset.Position(x.Pos()).Line,
							Column:      fset.Position(x.Pos()).Column,
							Expression:  fmt.Sprintf("%s.%s()", ident.Name, sel.Sel.Name),
							Description: fmt.Sprintf("Potencial chamada de método em ponteiro nil: %s.%s()", ident.Name, sel.Sel.Name),
							Severity:    "critical",
						})
					}
				}
			}
		}
		return true
	})

	return issues
}

// ValidateAndReport validates nil pointer issues and returns a ValidationResult
func (npv *NilPointerValidator) ValidateAndReport(ctx context.Context, projectPath string) (*ValidationResult, error) {
	issues, err := npv.Validate(ctx, projectPath)
	if err != nil {
		return nil, err
	}

	result := &ValidationResult{
		Path:        projectPath,
		Valid:       len(issues) == 0,
		Warnings:    []string{},
		Errors:      []string{},
		Checks:      []string{"nil_pointer"},
		Duration:    0,
		ValidatedAt: time.Now(),
	}

	for _, issue := range issues {
		relPath, _ := filepath.Rel(projectPath, issue.File)
		msg := fmt.Sprintf("%s:%d:%d - %s (%s)", relPath, issue.Line, issue.Column, issue.Description, issue.Expression)
		if issue.Severity == "critical" {
			result.Errors = append(result.Errors, msg)
		} else {
			result.Warnings = append(result.Warnings, msg)
		}
	}

	return result, nil
}
