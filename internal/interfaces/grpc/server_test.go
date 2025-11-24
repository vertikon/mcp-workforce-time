package grpc

import (
	"context"
	"net"
	"testing"
	"time"

	mcpv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/mcp/v1"
	"github.com/vertikon/mcp-workforce-time/internal/infrastructure/repositories"
	"github.com/vertikon/mcp-workforce-time/internal/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func TestMCPServerIntegration(t *testing.T) {
	// Setup: Create repository and service
	repo := repositories.NewMCPMemoryRepository()
	mcpService := services.NewMCPAppService(repo)

	// Create gRPC server
	config := DefaultServerConfig()
	config.EnableAuth = false // Disable auth for testing
	config.EnableLogging = false
	grpcServer := NewServer(config)

	// Register MCP service
	mcpServer := NewMCPServer(mcpService)
	grpcServer.RegisterService(mcpServer)

	// Start server
	lis, err := net.Listen("tcp", ":0") // Use random port
	if err != nil {
		t.Fatalf("Failed to listen: %v", err)
	}

	go func() {
		if err := grpcServer.Start(lis); err != nil {
			t.Errorf("Server failed: %v", err)
		}
	}()

	// Wait for server to start
	time.Sleep(100 * time.Millisecond)

	// Create client
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := mcpv1.NewMCPServiceClient(conn)

	// Test: CreateMCP
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	createResp, err := client.CreateMCP(ctx, &mcpv1.CreateMCPRequest{
		Name:        "test-mcp",
		Description: "Test MCP",
		Config: map[string]string{
			"stack": "go",
		},
	})

	if err != nil {
		t.Fatalf("CreateMCP failed: %v", err)
	}

	if createResp == nil || createResp.Id == "" {
		t.Error("Expected non-empty MCP ID")
	}

	// Test: GetMCP
	getResp, err := client.GetMCP(ctx, &mcpv1.GetMCPRequest{
		Id: createResp.Id,
	})

	if err != nil {
		t.Fatalf("GetMCP failed: %v", err)
	}

	if getResp.Name != "test-mcp" {
		t.Errorf("Expected name 'test-mcp', got '%s'", getResp.Name)
	}

	// Test: ListMCPs
	listResp, err := client.ListMCPs(ctx, &mcpv1.ListMCPsRequest{
		Limit:  "10",
		Offset: "0",
	})

	if err != nil {
		t.Fatalf("ListMCPs failed: %v", err)
	}

	if listResp.Total < 1 {
		t.Error("Expected at least 1 MCP")
	}

	// Cleanup
	grpcServer.Stop()
}

func TestMCPServerWithAuth(t *testing.T) {
	// Setup
	repo := repositories.NewMCPMemoryRepository()
	mcpService := services.NewMCPAppService(repo)

	config := DefaultServerConfig()
	config.EnableAuth = true
	grpcServer := NewServer(config)

	mcpServer := NewMCPServer(mcpService)
	grpcServer.RegisterService(mcpServer)

	lis, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("Failed to listen: %v", err)
	}

	go func() {
		if err := grpcServer.Start(lis); err != nil {
			t.Errorf("Server failed: %v", err)
		}
	}()

	time.Sleep(100 * time.Millisecond)

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := mcpv1.NewMCPServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test: Request without auth should fail (except health checks)
	_, err = client.CreateMCP(ctx, &mcpv1.CreateMCPRequest{
		Name: "test",
	})

	// Should fail with Unauthenticated
	if err == nil {
		t.Error("Expected authentication error")
	}

	grpcServer.Stop()
}

func TestMCPServerWithMetadata(t *testing.T) {
	repo := repositories.NewMCPMemoryRepository()
	mcpService := services.NewMCPAppService(repo)

	config := DefaultServerConfig()
	config.EnableAuth = false
	grpcServer := NewServer(config)

	mcpServer := NewMCPServer(mcpService)
	grpcServer.RegisterService(mcpServer)

	lis, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("Failed to listen: %v", err)
	}

	go func() {
		if err := grpcServer.Start(lis); err != nil {
			t.Errorf("Server failed: %v", err)
		}
	}()

	time.Sleep(100 * time.Millisecond)

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := mcpv1.NewMCPServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Add metadata
	md := metadata.New(map[string]string{
		"x-request-id": "test-123",
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	_, err = client.CreateMCP(ctx, &mcpv1.CreateMCPRequest{
		Name: "test-with-metadata",
	})

	if err != nil {
		t.Fatalf("CreateMCP with metadata failed: %v", err)
	}

	grpcServer.Stop()
}
