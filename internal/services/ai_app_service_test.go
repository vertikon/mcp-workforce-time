package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
	"github.com/vertikon/mcp-workforce-time/internal/infrastructure/llm"
)

// MockLLMClient is a mock implementation of LLMClient
type MockLLMClient struct {
	mock.Mock
}

func (m *MockLLMClient) Complete(ctx context.Context, prompt string, options *llm.CompletionOptions) (*llm.Completion, error) {
	args := m.Called(ctx, prompt, options)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*llm.Completion), args.Error(1)
}

func (m *MockLLMClient) Chat(ctx context.Context, messages []*llm.Message, options *llm.CompletionOptions) (*llm.Completion, error) {
	args := m.Called(ctx, messages, options)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*llm.Completion), args.Error(1)
}

func (m *MockLLMClient) ChatStream(ctx context.Context, messages []*llm.Message, options *llm.CompletionOptions) (<-chan *llm.Completion, error) {
	args := m.Called(ctx, messages, options)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(<-chan *llm.Completion), args.Error(1)
}

func (m *MockLLMClient) Embed(ctx context.Context, texts []string) ([][]float64, error) {
	args := m.Called(ctx, texts)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([][]float64), args.Error(1)
}

func TestAIAppService_Chat(t *testing.T) {
	tests := []struct {
		name    string
		req     *dtos.ChatRequest
		setup   func(*MockLLMClient)
		wantErr bool
	}{
		{
			name: "successful chat",
			req: &dtos.ChatRequest{
				Message:     "Hello",
				Model:       "gpt-3.5-turbo",
				Temperature: 0.7,
			},
			setup: func(client *MockLLMClient) {
				completion := &llm.Completion{
					Text:  "Hi there!",
					Model: "gpt-3.5-turbo",
					Usage: &llm.Usage{
						TotalTokens: 10,
					},
				}
				client.On("Chat", mock.Anything, mock.AnythingOfType("[]*llm.Message"), mock.AnythingOfType("*llm.CompletionOptions")).Return(completion, nil)
			},
			wantErr: false,
		},
		{
			name: "missing message",
			req: &dtos.ChatRequest{
				Message: "",
			},
			setup:   func(*MockLLMClient) {},
			wantErr: true,
		},
		{
			name: "LLM error",
			req: &dtos.ChatRequest{
				Message: "Hello",
			},
			setup: func(client *MockLLMClient) {
				client.On("Chat", mock.Anything, mock.AnythingOfType("[]*llm.Message"), mock.AnythingOfType("*llm.CompletionOptions")).Return(nil, errors.New("API error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := new(MockLLMClient)
			tt.setup(client)

			service := NewAIAppService(client)
			result, err := service.Chat(context.Background(), tt.req)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.NotEmpty(t, result.Response)
			}

			client.AssertExpectations(t)
		})
	}
}

func TestAIAppService_Generate(t *testing.T) {
	tests := []struct {
		name    string
		req     *dtos.GenerateRequest
		setup   func(*MockLLMClient)
		wantErr bool
	}{
		{
			name: "successful generation",
			req: &dtos.GenerateRequest{
				Prompt:      "Write a story",
				Model:       "gpt-3.5-turbo",
				Temperature: 0.8,
				MaxTokens:   1000,
			},
			setup: func(client *MockLLMClient) {
				completion := &llm.Completion{
					Text:  "Once upon a time...",
					Model: "gpt-3.5-turbo",
					Usage: &llm.Usage{
						TotalTokens: 50,
					},
				}
				client.On("Complete", mock.Anything, "Write a story", mock.AnythingOfType("*llm.CompletionOptions")).Return(completion, nil)
			},
			wantErr: false,
		},
		{
			name: "missing prompt",
			req: &dtos.GenerateRequest{
				Prompt: "",
			},
			setup:   func(*MockLLMClient) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := new(MockLLMClient)
			tt.setup(client)

			service := NewAIAppService(client)
			result, err := service.Generate(context.Background(), tt.req)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.NotEmpty(t, result.Content)
			}

			client.AssertExpectations(t)
		})
	}
}

func TestAIAppService_Embed(t *testing.T) {
	tests := []struct {
		name    string
		req     *dtos.EmbedRequest
		setup   func(*MockLLMClient)
		wantErr bool
	}{
		{
			name: "successful embedding",
			req: &dtos.EmbedRequest{
				Text:  "Hello world",
				Model: "text-embedding-ada-002",
			},
			setup: func(client *MockLLMClient) {
				embeddings := [][]float64{{0.1, 0.2, 0.3}}
				client.On("Embed", mock.Anything, []string{"Hello world"}).Return(embeddings, nil)
			},
			wantErr: false,
		},
		{
			name: "missing text",
			req: &dtos.EmbedRequest{
				Text: "",
			},
			setup:   func(*MockLLMClient) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := new(MockLLMClient)
			tt.setup(client)

			service := NewAIAppService(client)
			result, err := service.Embed(context.Background(), tt.req)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.NotEmpty(t, result.Embedding)
			}

			client.AssertExpectations(t)
		})
	}
}

func TestAIAppService_ListModels(t *testing.T) {
	client := new(MockLLMClient)
	service := NewAIAppService(client)

	models, err := service.ListModels(context.Background())

	assert.NoError(t, err)
	assert.NotNil(t, models)
	assert.Greater(t, len(models), 0)
}
