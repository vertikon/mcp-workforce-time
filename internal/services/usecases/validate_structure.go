package usecases

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/mcp/validators"
)

// ValidateStructureInput represents input for ValidateStructure use case
type ValidateStructureInput struct {
	Path       string
	StrictMode bool
}

// Validate validates the input
func (i *ValidateStructureInput) Validate() error {
	if i.Path == "" {
		return fmt.Errorf("path is required")
	}
	return nil
}

// ValidateStructureOutput represents output from ValidateStructure use case
type ValidateStructureOutput struct {
	Valid    bool
	Warnings []string
	Errors   []string
	Error    error
}

// IsSuccess returns true if the operation was successful
func (o *ValidateStructureOutput) IsSuccess() bool {
	return o.Error == nil && o.Valid
}

// GetError returns the error if any
func (o *ValidateStructureOutput) GetError() error {
	return o.Error
}

// ValidateStructureUseCase implements the ValidateStructure use case
type ValidateStructureUseCase struct {
	*BaseUseCase
	validator *validators.ValidatorFactory
}

// NewValidateStructureUseCase creates a new ValidateStructure use case
func NewValidateStructureUseCase(ctx context.Context, validator *validators.ValidatorFactory) *ValidateStructureUseCase {
	return &ValidateStructureUseCase{
		BaseUseCase: NewBaseUseCase(ctx),
		validator:   validator,
	}
}

// Execute executes the use case
func (uc *ValidateStructureUseCase) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	in, ok := input.(*ValidateStructureInput)
	if !ok {
		return nil, fmt.Errorf("invalid input type")
	}

	if err := in.Validate(); err != nil {
		return &ValidateStructureOutput{Error: err}, err
	}

	// Validate structure
	structureValidator := uc.validator.GetStructureValidator()
	req := validators.StructureRequest{
		Path:       in.Path,
		StrictMode: in.StrictMode,
	}

	result, err := structureValidator.Validate(ctx, req)
	if err != nil {
		return &ValidateStructureOutput{Error: err}, err
	}

	return &ValidateStructureOutput{
		Valid:    result.Valid,
		Warnings: result.Warnings,
		Errors:   result.Errors,
	}, nil
}
