package validators

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// ArchitectureValidator validates architectural compliance with MCP-HULK blocks (B1-B15)
type ArchitectureValidator struct {
	logger *zap.Logger
}

// NewArchitectureValidator creates a new architecture validator
func NewArchitectureValidator() *ArchitectureValidator {
	return &ArchitectureValidator{
		logger: logger.Get(),
	}
}

// BlockRule represents a validation rule for a specific block
type BlockRule struct {
	Block            string   `json:"block"`
	Name             string   `json:"name"`
	RequiredPaths    []string `json:"required_paths"`
	ForbiddenPaths   []string `json:"forbidden_paths"`
	AllowedImports   []string `json:"allowed_imports"`
	ForbiddenImports []string `json:"forbidden_imports"`
	Description      string   `json:"description"`
	Severity         string   `json:"severity"` // "critical", "warning"
}

// ArchitectureViolation represents an architectural violation
type ArchitectureViolation struct {
	Block       string `json:"block"`
	Type        string `json:"type"` // "path", "import", "dependency"
	Path        string `json:"path"`
	Description string `json:"description"`
	Severity    string `json:"severity"` // "critical", "warning"
}

// Validate validates architectural compliance
func (av *ArchitectureValidator) Validate(ctx context.Context, projectPath string) (*ValidationResult, error) {
	startTime := time.Now()
	result := &ValidationResult{
		Path:        projectPath,
		Valid:       true,
		Warnings:    []string{},
		Errors:      []string{},
		Checks:      []string{"architecture_compliance"},
		Duration:    0,
		ValidatedAt: time.Now(),
	}

	av.logger.Info("Starting architecture validation",
		zap.String("path", projectPath))

	rules := av.getBlockRules()
	violations := make([]ArchitectureViolation, 0)

	// Validate each block rule
	for _, rule := range rules {
		blockViolations := av.validateBlockRule(projectPath, rule)
		violations = append(violations, blockViolations...)
	}

	// Convert violations to errors/warnings
	for _, violation := range violations {
		msg := fmt.Sprintf("[%s] %s: %s", violation.Block, violation.Type, violation.Description)
		if violation.Severity == "critical" {
			result.Errors = append(result.Errors, msg)
			result.Valid = false
		} else {
			result.Warnings = append(result.Warnings, msg)
		}
	}

	result.Duration = time.Since(startTime)

	av.logger.Info("Architecture validation completed",
		zap.String("path", projectPath),
		zap.Bool("valid", result.Valid),
		zap.Int("violations", len(violations)),
		zap.Duration("duration", result.Duration))

	return result, nil
}

// getBlockRules returns validation rules for all blocks
func (av *ArchitectureValidator) getBlockRules() []BlockRule {
	return []BlockRule{
		// B3 - State Management: Não pode conter services
		{
			Block:          "B3",
			Name:           "State Management - No Services",
			ForbiddenPaths: []string{"internal/state/services", "internal/state/service"},
			Description:    "BLOCO-3 nunca pode conter services",
		},
		// B4 - Domain Layer: Não pode importar B7 (Infrastructure)
		{
			Block:            "B4",
			Name:             "Domain Layer - No Infrastructure Imports",
			ForbiddenImports: []string{"internal/infrastructure", "github.com/vertikon/mcp-workforce-time/internal/infrastructure"},
			Description:      "BLOCO-4 nunca importa BLOCO-7",
		},
		// B4 - Domain Layer: Não pode importar B8, B9, B13
		{
			Block: "B4",
			Name:  "Domain Layer - No Interface/Security/Scripts Imports",
			ForbiddenImports: []string{
				"internal/interfaces",
				"internal/security",
				"scripts",
				"github.com/vertikon/mcp-workforce-time/internal/interfaces",
				"github.com/vertikon/mcp-workforce-time/internal/security",
			},
			Description: "BLOCO-4 não conhece infraestrutura nem detalhes técnicos",
		},
		// B1 - Core Platform: Deve existir
		{
			Block:         "B1",
			Name:          "Core Platform - Exists",
			RequiredPaths: []string{"internal/core"},
			Description:   "B1 - Core Platform deve existir",
		},
		// B2 - MCP Protocol: Deve existir
		{
			Block:         "B2",
			Name:          "MCP Protocol - Exists",
			RequiredPaths: []string{"internal/mcp"},
			Description:   "B2 - MCP Protocol deve existir",
		},
		// B15 - Services Layer: Deve existir
		{
			Block:         "B15",
			Name:          "Services Layer - Exists",
			RequiredPaths: []string{"internal/services", "internal/application"},
			Description:   "B15 - Services Layer deve existir",
		},
	}
}

// validateBlockRule validates a single block rule
func (av *ArchitectureValidator) validateBlockRule(projectPath string, rule BlockRule) []ArchitectureViolation {
	violations := make([]ArchitectureViolation, 0)

	// Check forbidden paths
	for _, forbiddenPath := range rule.ForbiddenPaths {
		fullPath := filepath.Join(projectPath, forbiddenPath)
		if av.pathMatches(fullPath, forbiddenPath) {
			severity := rule.Severity
			if severity == "" {
				severity = "critical"
			}
			violations = append(violations, ArchitectureViolation{
				Block:       rule.Block,
				Type:        "path",
				Path:        forbiddenPath,
				Description: rule.Description,
				Severity:    severity,
			})
		}
	}

	// Check required paths
	for _, requiredPath := range rule.RequiredPaths {
		fullPath := filepath.Join(projectPath, requiredPath)
		if !av.pathExists(fullPath) {
			severity := rule.Severity
			if severity == "" {
				severity = "warning"
			}
			violations = append(violations, ArchitectureViolation{
				Block:       rule.Block,
				Type:        "path",
				Path:        requiredPath,
				Description: fmt.Sprintf("%s: caminho requerido não encontrado", rule.Description),
				Severity:    severity,
			})
		}
	}

	return violations
}

// pathMatches checks if a path matches a pattern (supports ** wildcard)
func (av *ArchitectureValidator) pathMatches(fullPath, pattern string) bool {
	// Simple pattern matching - convert ** to recursive search
	if strings.Contains(pattern, "**") {
		basePattern := strings.Replace(pattern, "**", "", -1)
		return strings.Contains(fullPath, basePattern)
	}
	return strings.Contains(fullPath, pattern)
}

// pathExists checks if a path exists
func (av *ArchitectureValidator) pathExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}
