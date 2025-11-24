package converters

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	mcpv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/mcp/v1"
	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
)

func TestToProtoCreateMCPRequest(t *testing.T) {
	tests := []struct {
		name     string
		dto      *dtos.CreateMCPRequest
		expected *mcpv1.CreateMCPRequest
	}{
		{
			name: "complete request",
			dto: &dtos.CreateMCPRequest{
				Name:        "test-mcp",
				Description: "Test description",
				Config: map[string]interface{}{
					"stack": "go",
					"path":  "/tmp/test",
				},
			},
			expected: &mcpv1.CreateMCPRequest{
				Name:        "test-mcp",
				Description: "Test description",
				Config: map[string]string{
					"stack": "go",
					"path":  "/tmp/test",
				},
			},
		},
		{
			name:     "nil request",
			dto:      nil,
			expected: nil,
		},
		{
			name: "empty config",
			dto: &dtos.CreateMCPRequest{
				Name:        "test",
				Description: "desc",
				Config:      nil,
			},
			expected: &mcpv1.CreateMCPRequest{
				Name:        "test",
				Description: "desc",
				Config:      map[string]string{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToProtoCreateMCPRequest(tt.dto)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.Equal(t, tt.expected.Name, result.Name)
				assert.Equal(t, tt.expected.Description, result.Description)
				assert.Equal(t, tt.expected.Config, result.Config)
			}
		})
	}
}

func TestFromProtoMCPResponse(t *testing.T) {
	tests := []struct {
		name     string
		proto    *mcpv1.MCPResponse
		expected *dtos.MCPResponse
	}{
		{
			name: "complete response",
			proto: &mcpv1.MCPResponse{
				Id:          "test-id",
				Name:        "test-mcp",
				Description: "Test description",
				Config: map[string]string{
					"stack": "go",
				},
				Status:    "active",
				CreatedAt: "2025-01-01T00:00:00Z",
				UpdatedAt: "2025-01-01T00:00:00Z",
			},
			expected: &dtos.MCPResponse{
				ID:          "test-id",
				Name:        "test-mcp",
				Description: "Test description",
				Config: map[string]interface{}{
					"stack": "go",
				},
				Status:    "active",
				CreatedAt: "2025-01-01T00:00:00Z",
				UpdatedAt: "2025-01-01T00:00:00Z",
			},
		},
		{
			name:     "nil response",
			proto:    nil,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FromProtoMCPResponse(tt.proto)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.Name, result.Name)
				assert.Equal(t, tt.expected.Description, result.Description)
				assert.Equal(t, tt.expected.Status, result.Status)
			}
		})
	}
}

func TestToProtoMCPResponse(t *testing.T) {
	tests := []struct {
		name     string
		dto      *dtos.MCPResponse
		expected *mcpv1.MCPResponse
	}{
		{
			name: "complete response",
			dto: &dtos.MCPResponse{
				ID:          "test-id",
				Name:        "test-mcp",
				Description: "Test description",
				Config: map[string]interface{}{
					"stack": "go",
					"path":  "/tmp/test",
				},
				Status:    "active",
				CreatedAt: "2025-01-01T00:00:00Z",
				UpdatedAt: "2025-01-01T00:00:00Z",
			},
			expected: &mcpv1.MCPResponse{
				Id:          "test-id",
				Name:        "test-mcp",
				Description: "Test description",
				Config: map[string]string{
					"stack": "go",
					"path":  "/tmp/test",
				},
				Status:    "active",
				CreatedAt: "2025-01-01T00:00:00Z",
				UpdatedAt: "2025-01-01T00:00:00Z",
			},
		},
		{
			name:     "nil response",
			dto:      nil,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToProtoMCPResponse(tt.dto)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.Equal(t, tt.expected.Id, result.Id)
				assert.Equal(t, tt.expected.Name, result.Name)
				assert.Equal(t, tt.expected.Config, result.Config)
			}
		})
	}
}

func TestToDTOCreateMCPRequest(t *testing.T) {
	tests := []struct {
		name     string
		proto    *mcpv1.CreateMCPRequest
		expected *dtos.CreateMCPRequest
	}{
		{
			name: "complete request",
			proto: &mcpv1.CreateMCPRequest{
				Name:        "test-mcp",
				Description: "Test description",
				Config: map[string]string{
					"stack": "go",
				},
			},
			expected: &dtos.CreateMCPRequest{
				Name:        "test-mcp",
				Description: "Test description",
				Config: map[string]interface{}{
					"stack": "go",
				},
			},
		},
		{
			name:     "nil request",
			proto:    nil,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToDTOCreateMCPRequest(tt.proto)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.Equal(t, tt.expected.Name, result.Name)
				assert.Equal(t, tt.expected.Description, result.Description)
				assert.Equal(t, tt.expected.Config, result.Config)
			}
		})
	}
}

func TestFromProtoListMCPsResponse(t *testing.T) {
	tests := []struct {
		name     string
		proto    *mcpv1.ListMCPsResponse
		expected int
	}{
		{
			name: "multiple mcps",
			proto: &mcpv1.ListMCPsResponse{
				Mcps: []*mcpv1.MCPResponse{
					{Id: "1", Name: "mcp1"},
					{Id: "2", Name: "mcp2"},
				},
				Total: 2,
			},
			expected: 2,
		},
		{
			name:     "nil response",
			proto:    nil,
			expected: 0,
		},
		{
			name: "empty response",
			proto: &mcpv1.ListMCPsResponse{
				Mcps:  []*mcpv1.MCPResponse{},
				Total: 0,
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FromProtoListMCPsResponse(tt.proto)
			assert.Len(t, result, tt.expected)
		})
	}
}
