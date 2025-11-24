// Package validators provides base validator interfaces and implementations
package validators

import (
	"context"
	"fmt"
	"time"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// Validator is the base interface for all validators
type Validator interface {
	// Validate performs validation and returns a result
	Validate(ctx context.Context, req interface{}) (*ValidationResult, error)

	// Name returns the validator name
	Name() string

	// Description returns the validator description
	Description() string
}

// BaseValidator provides a base implementation for validators
type BaseValidator struct {
	name        string
	description string
	logger      *zap.Logger
}

// NewBaseValidator creates a new base validator
func NewBaseValidator(name, description string) *BaseValidator {
	return &BaseValidator{
		name:        name,
		description: description,
		logger:      logger.Get(),
	}
}

// Name returns the validator name
func (b *BaseValidator) Name() string {
	return b.name
}

// Description returns the validator description
func (b *BaseValidator) Description() string {
	return b.description
}

// Logger returns the logger instance
func (b *BaseValidator) Logger() *zap.Logger {
	return b.logger
}

// LogValidationStart logs the start of validation
func (b *BaseValidator) LogValidationStart(ctx context.Context, req interface{}) {
	b.logger.Info("Validation started",
		zap.String("validator", b.name),
		zap.Any("request", req))
}

// LogValidationEnd logs the end of validation
func (b *BaseValidator) LogValidationEnd(ctx context.Context, result *ValidationResult, duration time.Duration) {
	b.logger.Info("Validation completed",
		zap.String("validator", b.name),
		zap.Bool("valid", result.Valid),
		zap.Int("error_count", len(result.Errors)),
		zap.Int("warning_count", len(result.Warnings)),
		zap.Duration("duration", duration))
}

// ValidationChain allows chaining multiple validators
type ValidationChain struct {
	validators []Validator
	logger     *zap.Logger
}

// NewValidationChain creates a new validation chain
func NewValidationChain(validators ...Validator) *ValidationChain {
	return &ValidationChain{
		validators: validators,
		logger:     logger.Get(),
	}
}

// Add adds a validator to the chain
func (vc *ValidationChain) Add(validator Validator) {
	vc.validators = append(vc.validators, validator)
}

// Validate runs all validators in the chain
func (vc *ValidationChain) Validate(ctx context.Context, req interface{}) (*ValidationResult, error) {
	if len(vc.validators) == 0 {
		return &ValidationResult{
			Valid:    true,
			Errors:   []string{},
			Warnings: []string{},
		}, nil
	}

	var allErrors []string
	var allWarnings []string
	var allChecks []string

	for _, validator := range vc.validators {
		result, err := validator.Validate(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("validator %s failed: %w", validator.Name(), err)
		}

		allErrors = append(allErrors, result.Errors...)
		allWarnings = append(allWarnings, result.Warnings...)
		if result.Checks != nil {
			allChecks = append(allChecks, result.Checks...)
		}
	}

	return &ValidationResult{
		Valid:    len(allErrors) == 0,
		Errors:   allErrors,
		Warnings: allWarnings,
		Checks:   allChecks,
	}, nil
}

// MergeResults merges multiple validation results into one
func MergeResults(results ...*ValidationResult) *ValidationResult {
	if len(results) == 0 {
		return &ValidationResult{
			Valid:    true,
			Errors:   []string{},
			Warnings: []string{},
		}
	}

	var allErrors []string
	var allWarnings []string
	var allChecks []string
	allValid := true

	for _, result := range results {
		if result == nil {
			continue
		}
		if !result.Valid {
			allValid = false
		}
		allErrors = append(allErrors, result.Errors...)
		allWarnings = append(allWarnings, result.Warnings...)
		if result.Checks != nil {
			allChecks = append(allChecks, result.Checks...)
		}
	}

	return &ValidationResult{
		Valid:    allValid,
		Errors:   allErrors,
		Warnings: allWarnings,
		Checks:   allChecks,
	}
}
