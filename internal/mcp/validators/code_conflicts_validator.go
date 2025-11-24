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

// CodeConflictsValidator detects duplicate declarations across packages
type CodeConflictsValidator struct {
	logger *zap.Logger
}

// NewCodeConflictsValidator creates a new code conflicts validator
func NewCodeConflictsValidator() *CodeConflictsValidator {
	return &CodeConflictsValidator{
		logger: logger.Get(),
	}
}

// Conflict represents a detected declaration conflict
type Conflict struct {
	Symbol      string   `json:"symbol"`
	Package     string   `json:"package"`
	Files       []string `json:"files"`
	Type        string   `json:"type"`     // "type", "func", "var", "const"
	Severity    string   `json:"severity"` // "critical", "warning"
	Description string   `json:"description"`
}

// Validate scans the project for declaration conflicts
func (ccv *CodeConflictsValidator) Validate(ctx context.Context, projectPath string) ([]Conflict, error) {
	startTime := time.Now()
	ccv.logger.Info("Starting code conflicts validation",
		zap.String("path", projectPath))

	conflicts := make([]Conflict, 0)
	symbolMap := make(map[string]map[string][]string) // package -> symbol -> files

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
			// Skip files with parse errors (they'll be caught by compilation check)
			return nil
		}

		// Extract package name
		pkgName := node.Name.Name
		if pkgName == "" {
			return nil
		}

		// Initialize package map if needed
		if symbolMap[pkgName] == nil {
			symbolMap[pkgName] = make(map[string][]string)
		}

		// Extract all declarations
		ast.Inspect(node, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncDecl:
				if x.Name != nil && !x.Name.IsExported() {
					return true // Skip unexported functions
				}
				if x.Name != nil {
					symbol := x.Name.Name
					relPath, _ := filepath.Rel(projectPath, path)
					symbolMap[pkgName][symbol] = append(symbolMap[pkgName][symbol], relPath)
				}
			case *ast.GenDecl:
				for _, spec := range x.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name != nil && !s.Name.IsExported() {
							return true
						}
						if s.Name != nil {
							symbol := s.Name.Name
							relPath, _ := filepath.Rel(projectPath, path)
							symbolMap[pkgName][symbol] = append(symbolMap[pkgName][symbol], relPath)
						}
					case *ast.ValueSpec:
						for _, name := range s.Names {
							if name != nil && !name.IsExported() {
								continue
							}
							if name != nil {
								symbol := name.Name
								relPath, _ := filepath.Rel(projectPath, path)
								symbolMap[pkgName][symbol] = append(symbolMap[pkgName][symbol], relPath)
							}
						}
					}
				}
			}
			return true
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk project: %w", err)
	}

	// Detect conflicts (same symbol declared in multiple files within same package)
	for pkg, symbols := range symbolMap {
		for symbol, files := range symbols {
			// Remove duplicates
			uniqueFiles := make(map[string]bool)
			for _, f := range files {
				uniqueFiles[f] = true
			}
			if len(uniqueFiles) > 1 {
				fileList := make([]string, 0, len(uniqueFiles))
				for f := range uniqueFiles {
					fileList = append(fileList, f)
				}
				conflicts = append(conflicts, Conflict{
					Symbol:      symbol,
					Package:     pkg,
					Files:       fileList,
					Type:        "unknown", // Could be enhanced to track type
					Severity:    "critical",
					Description: fmt.Sprintf("'%s' declarado em múltiplos arquivos do pacote '%s'", symbol, pkg),
				})
			}
		}
	}

	duration := time.Since(startTime)
	ccv.logger.Info("Code conflicts validation completed",
		zap.String("path", projectPath),
		zap.Int("conflicts", len(conflicts)),
		zap.Duration("duration", duration))

	return conflicts, nil
}

// ValidateAndReport validates conflicts and returns a ValidationResult
func (ccv *CodeConflictsValidator) ValidateAndReport(ctx context.Context, projectPath string) (*ValidationResult, error) {
	conflicts, err := ccv.Validate(ctx, projectPath)
	if err != nil {
		return nil, err
	}

	result := &ValidationResult{
		Path:        projectPath,
		Valid:       len(conflicts) == 0,
		Warnings:    []string{},
		Errors:      []string{},
		Checks:      []string{"code_conflicts"},
		Duration:    0,
		ValidatedAt: time.Now(),
	}

	for _, conflict := range conflicts {
		errorMsg := fmt.Sprintf("%s: '%s' declarado em %s", conflict.Package, conflict.Symbol, strings.Join(conflict.Files, ", "))
		result.Errors = append(result.Errors, errorMsg)
	}

	return result, nil
}
