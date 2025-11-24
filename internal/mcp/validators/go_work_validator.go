package validators

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// GoWorkValidator validates go.work files and module dependencies
type GoWorkValidator struct {
	logger *zap.Logger
}

// NewGoWorkValidator creates a new go.work validator
func NewGoWorkValidator() *GoWorkValidator {
	return &GoWorkValidator{
		logger: logger.Get(),
	}
}

// Validate validates go.work configuration and module dependencies
func (gwv *GoWorkValidator) Validate(ctx context.Context, projectPath string) (*ValidationResult, error) {
	startTime := time.Now()
	result := &ValidationResult{
		Path:        projectPath,
		Valid:       true,
		Warnings:    []string{},
		Errors:      []string{},
		Checks:      []string{"go_work", "go_mod", "dependencies"},
		Duration:    0,
		ValidatedAt: time.Now(),
	}

	gwv.logger.Info("Starting go.work validation",
		zap.String("path", projectPath))

	// Check for go.work file
	goWorkPath := filepath.Join(projectPath, "go.work")
	goWorkExists := fileExists(goWorkPath)

	// Check for go.mod file
	goModPath := filepath.Join(projectPath, "go.mod")
	if !fileExists(goModPath) {
		result.Valid = false
		result.Errors = append(result.Errors, "go.mod não encontrado")
		result.Duration = time.Since(startTime)
		return result, nil
	}

	// If go.work exists, validate it
	if goWorkExists {
		if err := gwv.validateGoWorkFile(goWorkPath, result); err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("Erro ao validar go.work: %v", err))
		}
	}

	// Validate go.mod
	if err := gwv.validateGoMod(goModPath, result); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("Erro ao validar go.mod: %v", err))
	}

	// Check if go mod tidy would fix issues
	if err := gwv.checkGoModTidy(projectPath, result); err != nil {
		result.Warnings = append(result.Warnings, fmt.Sprintf("go mod tidy pode resolver problemas: %v", err))
	}

	// Check if code compiles
	if err := gwv.checkCompilation(projectPath, result); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("Código não compila: %v", err))
	}

	result.Duration = time.Since(startTime)

	gwv.logger.Info("Go.work validation completed",
		zap.String("path", projectPath),
		zap.Bool("valid", result.Valid),
		zap.Int("errors", len(result.Errors)),
		zap.Int("warnings", len(result.Warnings)),
		zap.Duration("duration", result.Duration))

	return result, nil
}

// validateGoWorkFile validates the go.work file structure
func (gwv *GoWorkValidator) validateGoWorkFile(goWorkPath string, result *ValidationResult) error {
	content, err := os.ReadFile(goWorkPath)
	if err != nil {
		return err
	}

	contentStr := string(content)

	// Check for go directive
	if !strings.Contains(contentStr, "go ") {
		result.Warnings = append(result.Warnings, "go.work não contém diretiva 'go'")
	}

	// Check for use directives
	if !strings.Contains(contentStr, "use ") {
		result.Warnings = append(result.Warnings, "go.work não contém diretivas 'use'")
	}

	// Check if referenced modules exist
	lines := strings.Split(contentStr, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "use ") {
			modulePath := strings.TrimPrefix(trimmed, "use ")
			modulePath = strings.TrimSpace(modulePath)
			if modulePath != "" && !strings.HasPrefix(modulePath, "//") {
				// Check if module directory exists
				absPath := filepath.Join(filepath.Dir(goWorkPath), modulePath)
				if !fileExists(filepath.Join(absPath, "go.mod")) {
					result.Errors = append(result.Errors,
						fmt.Sprintf("go.work referencia módulo inexistente: %s", modulePath))
				}
			}
		}
	}

	return nil
}

// validateGoMod validates go.mod file
func (gwv *GoWorkValidator) validateGoMod(goModPath string, result *ValidationResult) error {
	content, err := os.ReadFile(goModPath)
	if err != nil {
		return err
	}

	contentStr := string(content)

	// Check for module declaration
	if !strings.Contains(contentStr, "module ") {
		result.Errors = append(result.Errors, "go.mod não contém declaração 'module'")
		result.Valid = false
	}

	// Check for Go version
	if !strings.Contains(contentStr, "go ") {
		result.Warnings = append(result.Warnings, "go.mod não contém versão do Go")
	}

	// Check for replace directives that might be broken
	lines := strings.Split(contentStr, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "replace ") {
			// Extract path after replace
			parts := strings.Fields(trimmed)
			if len(parts) >= 3 {
				replacePath := parts[2]
				// Check if it's a local path
				if strings.HasPrefix(replacePath, ".") || strings.Contains(replacePath, "\\") || strings.Contains(replacePath, "/") {
					// Try to resolve relative path
					absPath := filepath.Join(filepath.Dir(goModPath), replacePath)
					if !fileExists(filepath.Join(absPath, "go.mod")) {
						result.Errors = append(result.Errors,
							fmt.Sprintf("go.mod contém replace para caminho inexistente: %s", replacePath))
					}
				}
			}
		}
	}

	return nil
}

// checkGoModTidy checks if go mod tidy would fix issues
func (gwv *GoWorkValidator) checkGoModTidy(projectPath string, result *ValidationResult) error {
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = projectPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		outputStr := string(output)
		if strings.Contains(outputStr, "cannot find") ||
			strings.Contains(outputStr, "does not exist") ||
			strings.Contains(outputStr, "The system cannot find") {
			return fmt.Errorf("dependências não podem ser resolvidas: %s", outputStr)
		}
	}
	return nil
}

// checkCompilation checks if the code compiles
func (gwv *GoWorkValidator) checkCompilation(projectPath string, result *ValidationResult) error {
	// Try to compile the project
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = projectPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		outputStr := string(output)
		// Check for go.work specific errors
		if strings.Contains(outputStr, "does not contain modules listed in go.work") {
			return fmt.Errorf("problema com go.work: módulos não encontrados")
		}
		return fmt.Errorf("erro de compilação: %s", outputStr)
	}
	return nil
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}
