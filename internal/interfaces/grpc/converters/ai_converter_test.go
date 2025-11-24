package converters

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	aiv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/ai/v1"
	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
)

func TestToDTOChatRequest(t *testing.T) {
	tests := []struct {
		name     string
		proto    *aiv1.ChatRequest
		expected *dtos.ChatRequest
	}{
		{
			name: "complete request",
			proto: &aiv1.ChatRequest{
				Message:     "Hello",
				Context:     []string{"ctx1", "ctx2"},
				Model:       "glm-4.6-z.ai",
				Temperature: 0.7,
				Metadata: map[string]string{
					"source": "test",
				},
			},
			expected: &dtos.ChatRequest{
				Message:     "Hello",
				Context:     []string{"ctx1", "ctx2"},
				Model:       "glm-4.6-z.ai",
				Temperature: 0.7,
				Metadata: map[string]interface{}{
					"source": "test",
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
			result := ToDTOChatRequest(tt.proto)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.Equal(t, tt.expected.Message, result.Message)
				assert.Equal(t, tt.expected.Model, result.Model)
				assert.Equal(t, tt.expected.Temperature, result.Temperature)
			}
		})
	}
}

func TestToProtoChatResponse(t *testing.T) {
	tests := []struct {
		name     string
		dto      *dtos.ChatResponse
		expected *aiv1.ChatResponse
	}{
		{
			name: "complete response",
			dto: &dtos.ChatResponse{
				Response: "Hello, how can I help?",
				Model:    "glm-4.6-z.ai",
				Tokens:   10,
				Metadata: map[string]interface{}{
					"source": "test",
				},
			},
			expected: &aiv1.ChatResponse{
				Response: "Hello, how can I help?",
				Model:    "glm-4.6-z.ai",
				Tokens:   10,
				Metadata: map[string]string{
					"source": "test",
				},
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
			result := ToProtoChatResponse(tt.dto)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.Equal(t, tt.expected.Response, result.Response)
				assert.Equal(t, tt.expected.Model, result.Model)
				assert.Equal(t, tt.expected.Tokens, result.Tokens)
			}
		})
	}
}

func TestToProtoEmbedResponse(t *testing.T) {
	tests := []struct {
		name     string
		dto      *dtos.EmbedResponse
		expected *aiv1.EmbedResponse
	}{
		{
			name: "complete response",
			dto: &dtos.EmbedResponse{
				Embedding: []float64{0.1, 0.2, 0.3},
				Model:     "embedding-model",
				Metadata: map[string]interface{}{
					"dims": "1536",
				},
			},
			expected: &aiv1.EmbedResponse{
				Embedding: []float64{0.1, 0.2, 0.3},
				Model:     "embedding-model",
				Metadata: map[string]string{
					"dims": "1536",
				},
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
			result := ToProtoEmbedResponse(tt.dto)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.Equal(t, tt.expected.Model, result.Model)
				assert.Equal(t, len(tt.expected.Embedding), len(result.Embedding))
			}
		})
	}
}
