// Package serverless provides serverless compute implementations
package serverless

import (
	"context"

	cloudserverless "github.com/vertikon/mcp-workforce-time/internal/infrastructure/cloud/serverless"
)

// CloudFunctions provides cloud functions operations (GCP/Azure)
type CloudFunctions interface {
	// Invoke invokes a cloud function
	Invoke(ctx context.Context, functionName string, payload []byte) ([]byte, error)

	// CreateFunction creates a cloud function
	CreateFunction(ctx context.Context, config *FunctionConfig) error

	// DeleteFunction deletes a cloud function
	DeleteFunction(ctx context.Context, functionName string) error
}

// FunctionConfig is an alias to the cloud-level serverless configuration to avoid divergent structs.
type FunctionConfig = cloudserverless.FunctionConfig
