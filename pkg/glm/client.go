// Package glm provides GLM-4.6 client implementation
package glm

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

// glmClient implements GLMClient using GLM-4.6 API
type glmClient struct {
	apiKey     string
	baseURL    string
	timeout    time.Duration
	client     *http.Client
	logger     *zap.Logger
	maxRetries int
	retryDelay time.Duration
	connected  bool
}

// GLMConfig holds configuration for GLM client
type GLMConfig struct {
	APIKey     string
	BaseURL    string
	Timeout    time.Duration
	MaxRetries int
	RetryDelay time.Duration
}

// NewGLMClient creates a new GLM-4.6 client
func NewGLMClient(config *GLMConfig) (GLMClient, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	if config.APIKey == "" {
		return nil, fmt.Errorf("API key is required")
	}

	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = "https://open.bigmodel.cn/api/paas/v4"
	}

	timeout := config.Timeout
	if timeout == 0 {
		timeout = 60 * time.Second
	}

	maxRetries := config.MaxRetries
	if maxRetries == 0 {
		maxRetries = 3
	}

	retryDelay := config.RetryDelay
	if retryDelay == 0 {
		retryDelay = 1 * time.Second
	}

	return &glmClient{
		apiKey:     config.APIKey,
		baseURL:    baseURL,
		timeout:    timeout,
		logger:     logger.Get(),
		maxRetries: maxRetries,
		retryDelay: retryDelay,
		connected:  true, // HTTP client is always "connected"
		client: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

// Chat generates a chat completion
func (c *glmClient) Chat(ctx context.Context, messages []*Message, options *ChatOptions) (*ChatResponse, error) {
	if len(messages) == 0 {
		return nil, fmt.Errorf("messages cannot be empty")
	}

	if options == nil {
		options = &ChatOptions{
			Model:       "glm-4",
			Temperature: 0.7,
			MaxTokens:   1000,
		}
	}

	c.logger.Info("Generating GLM chat completion",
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
		"model":    options.Model,
		"messages": apiMessages,
	}

	if options.Temperature > 0 {
		payload["temperature"] = options.Temperature
	}
	if options.MaxTokens > 0 {
		payload["max_tokens"] = options.MaxTokens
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

	resp, err := c.executeWithRetry(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	var result ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	return &result, nil
}

// ChatStream generates a streaming chat completion
func (c *glmClient) ChatStream(ctx context.Context, messages []*Message, options *ChatOptions) (<-chan *ChatChunk, error) {
	if len(messages) == 0 {
		return nil, fmt.Errorf("messages cannot be empty")
	}

	if options == nil {
		options = &ChatOptions{
			Model:       "glm-4",
			Temperature: 0.7,
			MaxTokens:   1000,
			Stream:      true,
		}
	}

	options.Stream = true

	c.logger.Info("Generating GLM streaming chat completion",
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
		"model":    options.Model,
		"messages": apiMessages,
		"stream":   true,
	}

	if options.Temperature > 0 {
		payload["temperature"] = options.Temperature
	}
	if options.MaxTokens > 0 {
		payload["max_tokens"] = options.MaxTokens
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

	resp, err := c.executeWithRetry(ctx, req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	ch := make(chan *ChatChunk, 10)

	go func() {
		defer resp.Body.Close()
		defer close(ch)

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}

			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				break
			}

			var chunk ChatChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				c.logger.Warn("Failed to parse stream chunk", zap.Error(err))
				continue
			}

			ch <- &chunk

			// Check if finished
			if len(chunk.Choices) > 0 && chunk.Choices[0].FinishReason != "" {
				break
			}
		}

		if err := scanner.Err(); err != nil {
			c.logger.Error("Error reading stream", zap.Error(err))
		}
	}()

	return ch, nil
}

// Embed generates embeddings for text
func (c *glmClient) Embed(ctx context.Context, texts []string) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("texts cannot be empty")
	}

	c.logger.Info("Generating GLM embeddings",
		zap.Int("text_count", len(texts)),
	)

	// GLM embedding API
	embeddings := make([][]float64, len(texts))
	for i, text := range texts {
		payload := map[string]interface{}{
			"model": "embedding-2",
			"input": text,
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

		resp, err := c.executeWithRetry(ctx, req)
		if err != nil {
			return nil, err
		}

		var result struct {
			Data []struct {
				Embedding []float64 `json:"embedding"`
			} `json:"data"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}

		resp.Body.Close()

		if len(result.Data) > 0 {
			embeddings[i] = result.Data[0].Embedding
		}
	}

	return embeddings, nil
}

// IsConnected returns whether the client is connected
func (c *glmClient) IsConnected() bool {
	return c.connected
}

// executeWithRetry executes an HTTP request with retry logic
func (c *glmClient) executeWithRetry(ctx context.Context, req *http.Request) (*http.Response, error) {
	var resp *http.Response
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			delay := c.retryDelay * time.Duration(1<<uint(attempt-1))
			c.logger.Warn("Retrying GLM request",
				zap.Int("attempt", attempt),
				zap.Duration("delay", delay),
			)
			time.Sleep(delay)
		}

		resp, lastErr = c.client.Do(req)
		if lastErr == nil && resp.StatusCode == http.StatusOK {
			return resp, nil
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

	return resp, nil
}
