// Package protocol provides MCP client implementations
package protocol

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// MCPClient is the interface for MCP protocol clients
type MCPClient interface {
	// Initialize initializes the MCP connection
	Initialize(ctx context.Context) (*InitializeResult, error)

	// CallTool calls a tool by name with arguments
	CallTool(ctx context.Context, name string, args interface{}) (*ToolResult, error)

	// ListTools lists all available tools
	ListTools(ctx context.Context) ([]Tool, error)

	// Close closes the client connection
	Close() error

	// IsConnected returns whether the client is connected
	IsConnected() bool
}

// ClientConfig holds configuration for MCP clients
type ClientConfig struct {
	Transport string            `json:"transport"`         // "stdio" or "sse"
	Command   []string          `json:"command,omitempty"` // For stdio transport
	URL       string            `json:"url,omitempty"`     // For SSE transport
	Headers   map[string]string `json:"headers,omitempty"`
	Timeout   time.Duration     `json:"timeout"`
}

// StdioClient implements MCPClient using stdio transport
type StdioClient struct {
	config    *ClientConfig
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	stdout    io.ReadCloser
	scanner   *bufio.Scanner
	logger    *zap.Logger
	connected bool
	mu        sync.RWMutex
	requestID int64
	idMu      sync.Mutex
}

// NewStdioClient creates a new stdio-based MCP client
func NewStdioClient(config *ClientConfig) (*StdioClient, error) {
	if config.Transport != "stdio" {
		return nil, fmt.Errorf("StdioClient requires transport='stdio'")
	}
	if len(config.Command) == 0 {
		return nil, fmt.Errorf("command is required for stdio transport")
	}

	return &StdioClient{
		config:    config,
		logger:    logger.Get(),
		connected: false,
		requestID: 0,
	}, nil
}

// Initialize initializes the stdio connection
func (c *StdioClient) Initialize(ctx context.Context) (*InitializeResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.connected {
		return nil, fmt.Errorf("client already initialized")
	}

	// Start the command
	c.cmd = exec.CommandContext(ctx, c.config.Command[0], c.config.Command[1:]...)
	var err error
	c.stdin, err = c.cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	c.stdout, err = c.cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	if err := c.cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start command: %w", err)
	}

	c.scanner = bufio.NewScanner(c.stdout)
	c.connected = true

	// Send initialize request
	initReq := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "initialize",
		ID:      c.nextID(),
		Params: InitializeParams{
			ProtocolVersion: "2024-11-05",
			Capabilities:    make(map[string]interface{}),
			ClientInfo: map[string]interface{}{
				"name":    "mcp-workforce-time-client",
				"version": "1.0.0",
			},
		},
	}

	reqData, err := json.Marshal(initReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal initialize request: %w", err)
	}

	reqData = append(reqData, '\n')
	if _, err := c.stdin.Write(reqData); err != nil {
		return nil, fmt.Errorf("failed to write initialize request: %w", err)
	}

	// Read response
	if !c.scanner.Scan() {
		return nil, fmt.Errorf("failed to read initialize response")
	}

	var resp JSONRPCResponse
	if err := json.Unmarshal(c.scanner.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal initialize response: %w", err)
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("initialize error: %s", resp.Error.Message)
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid initialize result format")
	}

	initResult := &InitializeResult{
		ProtocolVersion: getString(result, "protocolVersion"),
		Capabilities:    getMap(result, "capabilities"),
		ServerInfo:      getMap(result, "serverInfo"),
	}

	return initResult, nil
}

// CallTool calls a tool by name
func (c *StdioClient) CallTool(ctx context.Context, name string, args interface{}) (*ToolResult, error) {
	c.mu.RLock()
	if !c.connected {
		c.mu.RUnlock()
		return nil, fmt.Errorf("client not connected")
	}
	c.mu.RUnlock()

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		ID:      c.nextID(),
		Params: CallToolRequest{
			Name:      name,
			Arguments: args,
		},
	}

	reqData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal call tool request: %w", err)
	}

	reqData = append(reqData, '\n')
	c.mu.Lock()
	_, err = c.stdin.Write(reqData)
	c.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("failed to write call tool request: %w", err)
	}

	if !c.scanner.Scan() {
		return nil, fmt.Errorf("failed to read call tool response")
	}

	var resp JSONRPCResponse
	if err := json.Unmarshal(c.scanner.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal call tool response: %w", err)
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("call tool error: %s", resp.Error.Message)
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid call tool result format")
	}

	toolResult := &ToolResult{
		Content: getArray(result, "content"),
		IsError: getBool(result, "isError"),
	}

	return toolResult, nil
}

// ListTools lists all available tools
func (c *StdioClient) ListTools(ctx context.Context) ([]Tool, error) {
	c.mu.RLock()
	if !c.connected {
		c.mu.RUnlock()
		return nil, fmt.Errorf("client not connected")
	}
	c.mu.RUnlock()

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/list",
		ID:      c.nextID(),
	}

	reqData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal list tools request: %w", err)
	}

	reqData = append(reqData, '\n')
	c.mu.Lock()
	_, err = c.stdin.Write(reqData)
	c.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("failed to write list tools request: %w", err)
	}

	if !c.scanner.Scan() {
		return nil, fmt.Errorf("failed to read list tools response")
	}

	var resp JSONRPCResponse
	if err := json.Unmarshal(c.scanner.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal list tools response: %w", err)
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("list tools error: %s", resp.Error.Message)
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid list tools result format")
	}

	toolsData := getArray(result, "tools")
	tools := make([]Tool, 0, len(toolsData))
	for _, toolData := range toolsData {
		toolMap, ok := toolData.(map[string]interface{})
		if !ok {
			continue
		}
		tools = append(tools, Tool{
			Name:        getString(toolMap, "name"),
			Description: getString(toolMap, "description"),
			InputSchema: getMap(toolMap, "inputSchema"),
		})
	}

	return tools, nil
}

// Close closes the stdio connection
func (c *StdioClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.connected {
		return nil
	}

	c.connected = false

	if c.stdin != nil {
		c.stdin.Close()
	}
	if c.stdout != nil {
		c.stdout.Close()
	}
	if c.cmd != nil {
		c.cmd.Process.Kill()
		c.cmd.Wait()
	}

	return nil
}

// IsConnected returns whether the client is connected
func (c *StdioClient) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.connected
}

func (c *StdioClient) nextID() int64 {
	c.idMu.Lock()
	defer c.idMu.Unlock()
	c.requestID++
	return c.requestID
}

// HTTPClient implements MCPClient using HTTP/SSE transport
type HTTPClient struct {
	config    *ClientConfig
	client    *http.Client
	url       string
	logger    *zap.Logger
	connected bool
	mu        sync.RWMutex
	requestID int64
	idMu      sync.Mutex
}

// NewHTTPClient creates a new HTTP-based MCP client
func NewHTTPClient(config *ClientConfig) (*HTTPClient, error) {
	if config.Transport != "sse" {
		return nil, fmt.Errorf("HTTPClient requires transport='sse'")
	}
	if config.URL == "" {
		return nil, fmt.Errorf("url is required for SSE transport")
	}

	timeout := config.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &HTTPClient{
		config:    config,
		client:    &http.Client{Timeout: timeout},
		url:       config.URL,
		logger:    logger.Get(),
		connected: false,
		requestID: 0,
	}, nil
}

// Initialize initializes the HTTP connection
func (c *HTTPClient) Initialize(ctx context.Context) (*InitializeResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.connected {
		return nil, fmt.Errorf("client already initialized")
	}

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "initialize",
		ID:      c.nextID(),
		Params: InitializeParams{
			ProtocolVersion: "2024-11-05",
			Capabilities:    make(map[string]interface{}),
			ClientInfo: map[string]interface{}{
				"name":    "mcp-workforce-time-client",
				"version": "1.0.0",
			},
		},
	}

	resp, err := c.sendRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid initialize result format")
	}

	initResult := &InitializeResult{
		ProtocolVersion: getString(result, "protocolVersion"),
		Capabilities:    getMap(result, "capabilities"),
		ServerInfo:      getMap(result, "serverInfo"),
	}

	c.connected = true
	return initResult, nil
}

// CallTool calls a tool by name
func (c *HTTPClient) CallTool(ctx context.Context, name string, args interface{}) (*ToolResult, error) {
	c.mu.RLock()
	if !c.connected {
		c.mu.RUnlock()
		return nil, fmt.Errorf("client not connected")
	}
	c.mu.RUnlock()

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		ID:      c.nextID(),
		Params: CallToolRequest{
			Name:      name,
			Arguments: args,
		},
	}

	resp, err := c.sendRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid call tool result format")
	}

	toolResult := &ToolResult{
		Content: getArray(result, "content"),
		IsError: getBool(result, "isError"),
	}

	return toolResult, nil
}

// ListTools lists all available tools
func (c *HTTPClient) ListTools(ctx context.Context) ([]Tool, error) {
	c.mu.RLock()
	if !c.connected {
		c.mu.RUnlock()
		return nil, fmt.Errorf("client not connected")
	}
	c.mu.RUnlock()

	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/list",
		ID:      c.nextID(),
	}

	resp, err := c.sendRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid list tools result format")
	}

	toolsData := getArray(result, "tools")
	tools := make([]Tool, 0, len(toolsData))
	for _, toolData := range toolsData {
		toolMap, ok := toolData.(map[string]interface{})
		if !ok {
			continue
		}
		tools = append(tools, Tool{
			Name:        getString(toolMap, "name"),
			Description: getString(toolMap, "description"),
			InputSchema: getMap(toolMap, "inputSchema"),
		})
	}

	return tools, nil
}

// Close closes the HTTP connection
func (c *HTTPClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.connected = false
	return nil
}

// IsConnected returns whether the client is connected
func (c *HTTPClient) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.connected
}

func (c *HTTPClient) sendRequest(ctx context.Context, req *JSONRPCRequest) (*JSONRPCResponse, error) {
	reqData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.url, bytes.NewReader(reqData))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	for k, v := range c.config.Headers {
		httpReq.Header.Set(k, v)
	}

	httpResp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %d", httpResp.StatusCode)
	}

	var resp JSONRPCResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("JSON-RPC error: %s", resp.Error.Message)
	}

	return &resp, nil
}

func (c *HTTPClient) nextID() int64 {
	c.idMu.Lock()
	defer c.idMu.Unlock()
	c.requestID++
	return c.requestID
}

// NewMCPClient creates a new MCP client based on the transport type
func NewMCPClient(config *ClientConfig) (MCPClient, error) {
	if config == nil {
		return nil, fmt.Errorf("config is required")
	}

	switch config.Transport {
	case "stdio":
		return NewStdioClient(config)
	case "sse":
		return NewHTTPClient(config)
	default:
		return nil, fmt.Errorf("unsupported transport: %s", config.Transport)
	}
}

// Helper functions for type conversion
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getMap(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key]; ok {
		if m, ok := v.(map[string]interface{}); ok {
			return m
		}
	}
	return make(map[string]interface{})
}

func getArray(m map[string]interface{}, key string) []interface{} {
	if v, ok := m[key]; ok {
		if a, ok := v.([]interface{}); ok {
			return a
		}
	}
	return []interface{}{}
}

func getBool(m map[string]interface{}, key string) bool {
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}
