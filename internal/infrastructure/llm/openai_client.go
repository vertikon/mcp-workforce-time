// Package llm provides LLM client implementations
package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// LLMClient provides LLM operations
type LLMClient interface {
	// Complete generates a completion from a prompt
	Complete(ctx context.Context, prompt string, options *CompletionOptions) (*Completion, error)

	// Chat generates a chat completion
	Chat(ctx context.Context, messages []*Message, options *CompletionOptions) (*Completion, error)

	// ChatStream generates a streaming chat completion
	ChatStream(ctx context.Context, messages []*Message, options *CompletionOptions) (<-chan *Completion, error)

	// Embed generates embeddings for text
	Embed(ctx context.Context, texts []string) ([][]float64, error)
}

// Message represents a chat message
type Message struct {
	Role    string
	Content string
}

// CompletionOptions represents completion options
type CompletionOptions struct {
	Model       string
	Temperature float64
	MaxTokens   int
	TopP        float64
	Stream      bool
}

// Completion represents a completion result
type Completion struct {
	Text         string
	Model        string
	Usage        *Usage
	FinishReason string
}

// Usage represents token usage
type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// openaiClient implements LLMClient using OpenAI API
type openaiClient struct {
	apiKey     string
	baseURL    string
	timeout    time.Duration
	client     *http.Client
	logger     *zap.Logger
	maxRetries int
	retryDelay time.Duration
}

// NewOpenAIClient creates a new OpenAI client
func NewOpenAIClient(apiKey string, baseURL string, timeout time.Duration) LLMClient {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	if timeout == 0 {
		timeout = 60 * time.Second
	}

	return &openaiClient{
		apiKey:     apiKey,
		baseURL:    baseURL,
		timeout:    timeout,
		logger:     logger.Get(),
		maxRetries: 3,
		retryDelay: 1 * time.Second,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// Complete generates a completion from a prompt
func (c *openaiClient) Complete(ctx context.Context, prompt string, options *CompletionOptions) (*Completion, error) {
	if prompt == "" {
		return nil, fmt.Errorf("prompt cannot be empty")
	}

	if options == nil {
		options = &CompletionOptions{
			Model:       "gpt-3.5-turbo",
			Temperature: 0.7,
			MaxTokens:   1000,
		}
	}

	c.logger.Info("Generating OpenAI completion",
		zap.String("model", options.Model),
		zap.Int("prompt_length", len(prompt)),
	)

	payload := map[string]interface{}{
		"model":       options.Model,
		"prompt":      prompt,
		"temperature": options.Temperature,
		"max_tokens":  options.MaxTokens,
	}

	if options.TopP > 0 {
		payload["top_p"] = options.TopP
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/completions", c.baseURL), bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	var resp *http.Response
	var lastErr error

	// Retry logic with exponential backoff
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			delay := c.retryDelay * time.Duration(1<<uint(attempt-1))
			c.logger.Warn("Retrying OpenAI request",
				zap.Int("attempt", attempt),
				zap.Duration("delay", delay),
			)
			time.Sleep(delay)
		}

		resp, lastErr = c.client.Do(req)
		if lastErr == nil && resp.StatusCode == http.StatusOK {
			break
		}

		if resp != nil {
			resp.Body.Close()
		}

		if lastErr == nil && resp.StatusCode == http.StatusTooManyRequests {
			continue
		}

		if lastErr == nil && resp.StatusCode >= 500 {
			continue
		}

		if lastErr == nil && resp.StatusCode < 500 {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
		}
	}

	if lastErr != nil {
		return nil, fmt.Errorf("failed to execute request after %d attempts: %w", c.maxRetries+1, lastErr)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	var result struct {
		ID      string `json:"id"`
		Choices []struct {
			Text         string `json:"text"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
		Model string `json:"model"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	return &Completion{
		Text:         result.Choices[0].Text,
		Model:        result.Model,
		FinishReason: result.Choices[0].FinishReason,
		Usage: &Usage{
			PromptTokens:     result.Usage.PromptTokens,
			CompletionTokens: result.Usage.CompletionTokens,
			TotalTokens:      result.Usage.TotalTokens,
		},
	}, nil
}

// Chat generates a chat completion
func (c *openaiClient) Chat(ctx context.Context, messages []*Message, options *CompletionOptions) (*Completion, error) {
	if len(messages) == 0 {
		return nil, fmt.Errorf("messages cannot be empty")
	}

	if options == nil {
		options = &CompletionOptions{
			Model:       "gpt-3.5-turbo",
			Temperature: 0.7,
			MaxTokens:   1000,
		}
	}

	c.logger.Info("Generating OpenAI chat completion",
		zap.String("model", options.Model),
		zap.Int("message_count", len(messages)),
	)

	// Convert messages to API format
	apiMessages := make([]map[string]string, len(messages))
	for i, msg := range messages {
		apiMessages[i] = map[string]string{
			"role":    msg.Role,
			"content": msg.Content,
		}
	}

	payload := map[string]interface{}{
		"model":       options.Model,
		"messages":    apiMessages,
		"temperature": options.Temperature,
		"max_tokens":  options.MaxTokens,
	}

	if options.TopP > 0 {
		payload["top_p"] = options.TopP
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/chat/completions", c.baseURL), bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	var resp *http.Response
	var lastErr error

	// Retry logic with exponential backoff
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			delay := c.retryDelay * time.Duration(1<<uint(attempt-1))
			c.logger.Warn("Retrying OpenAI chat request",
				zap.Int("attempt", attempt),
				zap.Duration("delay", delay),
			)
			time.Sleep(delay)
		}

		resp, lastErr = c.client.Do(req)
		if lastErr == nil && resp.StatusCode == http.StatusOK {
			break
		}

		if resp != nil {
			resp.Body.Close()
		}

		if lastErr == nil && resp.StatusCode == http.StatusTooManyRequests {
			continue
		}

		if lastErr == nil && resp.StatusCode >= 500 {
			continue
		}

		if lastErr == nil && resp.StatusCode < 500 {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
		}
	}

	if lastErr != nil {
		return nil, fmt.Errorf("failed to execute request after %d attempts: %w", c.maxRetries+1, lastErr)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	var result struct {
		ID      string `json:"id"`
		Choices []struct {
			Message struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
		Model string `json:"model"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	return &Completion{
		Text:         result.Choices[0].Message.Content,
		Model:        result.Model,
		FinishReason: result.Choices[0].FinishReason,
		Usage: &Usage{
			PromptTokens:     result.Usage.PromptTokens,
			CompletionTokens: result.Usage.CompletionTokens,
			TotalTokens:      result.Usage.TotalTokens,
		},
	}, nil
}

// Embed generates embeddings for text
func (c *openaiClient) Embed(ctx context.Context, texts []string) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("texts cannot be empty")
	}

	c.logger.Info("Generating OpenAI embeddings",
		zap.Int("text_count", len(texts)),
	)

	payload := map[string]interface{}{
		"model": "text-embedding-ada-002",
		"input": texts,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/embeddings", c.baseURL), bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	var resp *http.Response
	var lastErr error

	// Retry logic with exponential backoff
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			delay := c.retryDelay * time.Duration(1<<uint(attempt-1))
			c.logger.Warn("Retrying OpenAI embeddings request",
				zap.Int("attempt", attempt),
				zap.Duration("delay", delay),
			)
			time.Sleep(delay)
		}

		resp, lastErr = c.client.Do(req)
		if lastErr == nil && resp.StatusCode == http.StatusOK {
			break
		}

		if resp != nil {
			resp.Body.Close()
		}

		if lastErr == nil && resp.StatusCode == http.StatusTooManyRequests {
			continue
		}

		if lastErr == nil && resp.StatusCode >= 500 {
			continue
		}

		if lastErr == nil && resp.StatusCode < 500 {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
		}
	}

	if lastErr != nil {
		return nil, fmt.Errorf("failed to execute request after %d attempts: %w", c.maxRetries+1, lastErr)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	embeddings := make([][]float64, len(result.Data))
	for i, item := range result.Data {
		embeddings[i] = item.Embedding
	}

	return embeddings, nil
}

// ChatStream generates a streaming chat completion
func (c *openaiClient) ChatStream(ctx context.Context, messages []*Message, options *CompletionOptions) (<-chan *Completion, error) {
	if len(messages) == 0 {
		return nil, fmt.Errorf("messages cannot be empty")
	}

	if options == nil {
		options = &CompletionOptions{
			Model:       "gpt-3.5-turbo",
			Temperature: 0.7,
			MaxTokens:   1000,
			Stream:      true,
		}
	}

	options.Stream = true

	c.logger.Info("Generating OpenAI streaming chat completion",
		zap.String("model", options.Model),
		zap.Int("message_count", len(messages)),
	)

	// Convert messages to API format
	apiMessages := make([]map[string]string, len(messages))
	for i, msg := range messages {
		apiMessages[i] = map[string]string{
			"role":    msg.Role,
			"content": msg.Content,
		}
	}

	payload := map[string]interface{}{
		"model":       options.Model,
		"messages":    apiMessages,
		"temperature": options.Temperature,
		"max_tokens":  options.MaxTokens,
		"stream":      true,
	}

	if options.TopP > 0 {
		payload["top_p"] = options.TopP
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/chat/completions", c.baseURL), bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	ch := make(chan *Completion, 10)

	go func() {
		defer resp.Body.Close()
		defer close(ch)

		scanner := bufio.NewScanner(resp.Body)
		var fullText strings.Builder

		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}

			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				break
			}

			var streamChunk struct {
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
					FinishReason string `json:"finish_reason"`
				} `json:"choices"`
				Model string `json:"model"`
			}

			if err := json.Unmarshal([]byte(data), &streamChunk); err != nil {
				c.logger.Warn("Failed to parse stream chunk", zap.Error(err))
				continue
			}

			if len(streamChunk.Choices) > 0 {
				content := streamChunk.Choices[0].Delta.Content
				fullText.WriteString(content)

				ch <- &Completion{
					Text:         content,
					Model:        streamChunk.Model,
					FinishReason: streamChunk.Choices[0].FinishReason,
				}

				if streamChunk.Choices[0].FinishReason != "" {
					break
				}
			}
		}

		if err := scanner.Err(); err != nil {
			c.logger.Error("Error reading stream", zap.Error(err))
		}
	}()

	return ch, nil
}
