# API Documentation

This directory contains the API definitions for MCP-HULK using Protocol Buffers (protobuf) and gRPC.

## Directory Structure

```
api/
├── proto/              # Protobuf definitions (.proto files)
│   ├── mcp.proto
│   ├── ai.proto
│   ├── template.proto
│   └── monitoring.proto
└── generated/          # Generated Go code (not committed to git)
    └── go/
        ├── mcp/v1/
        ├── ai/v1/
        ├── template/v1/
        └── monitoring/v1/
```

## Requirements

To generate Go code from protobuf files, you need:

1. **Protocol Buffer Compiler (protoc)**
   ```bash
   # macOS
   brew install protobuf

   # Ubuntu/Debian
   sudo apt-get install protobuf-compiler

   # Or download from: https://grpc.io/docs/protoc-installation/
   ```

2. **Go plugins for protoc**
   ```bash
   # Install Go protobuf plugin
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

   # Install Go gRPC plugin
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   ```

   Or use the Makefile:
   ```bash
   make proto-install
   ```

## Generating Code

### Using Makefile (Recommended)
```bash
# Generate all protobuf code
make proto

# Clean generated files
make clean
```

### Using Script Directly
```bash
# Generate all protobuf code
./scripts/generate-proto.sh
```

### Manual Generation
```bash
# MCP service
protoc \
    --go_out=api/generated/go \
    --go_opt=paths=source_relative \
    --go-grpc_out=api/generated/go \
    --go-grpc_opt=paths=source_relative \
    --proto_path=api/proto \
    api/proto/mcp.proto

# Repeat for ai.proto, template.proto, monitoring.proto
```

## Services

### 1. MCP Service (`mcp.proto`)
Manages Model Context Protocol instances.

**Operations:**
- `CreateMCP` - Create a new MCP
- `ListMCPs` - List all MCPs
- `GetMCP` - Get an MCP by ID
- `UpdateMCP` - Update an MCP
- `DeleteMCP` - Delete an MCP
- `GenerateMCP` - Generate an MCP from template
- `ValidateMCP` - Validate an MCP

### 2. AI Service (`ai.proto`)
Provides AI operations like chat, generation, and embeddings.

**Operations:**
- `Chat` - Perform chat completion
- `Generate` - Generate text
- `Embed` - Generate embeddings
- `ListModels` - List available AI models

### 3. Template Service (`template.proto`)
Manages MCP templates.

**Operations:**
- `CreateTemplate` - Create a template
- `ListTemplates` - List all templates
- `GetTemplate` - Get a template by ID
- `UpdateTemplate` - Update a template
- `DeleteTemplate` - Delete a template

### 4. Monitoring Service (`monitoring.proto`)
Provides monitoring, health checks, and metrics.

**Operations:**
- `GetMetrics` - Get system metrics
- `GetHealth` - Check system health
- `GetStatus` - Get system status

## Generated Files

After running `make proto`, you'll find generated files in:

```
api/generated/go/
├── mcp/v1/
│   ├── mcp.pb.go           # Protocol buffer types
│   └── mcp_grpc.pb.go      # gRPC service definitions
├── ai/v1/
│   ├── ai.pb.go
│   └── ai_grpc.pb.go
├── template/v1/
│   ├── template.pb.go
│   └── template_grpc.pb.go
└── monitoring/v1/
    ├── monitoring.pb.go
    └── monitoring_grpc.pb.go
```

## Usage Example

```go
import (
    mcpv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/mcp/v1"
    "google.golang.org/grpc"
)

// Create gRPC client
conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
if err != nil {
    log.Fatal(err)
}
defer conn.Close()

client := mcpv1.NewMCPServiceClient(conn)

// Call CreateMCP
resp, err := client.CreateMCP(context.Background(), &mcpv1.CreateMCPRequest{
    Name:        "my-mcp",
    Description: "My MCP instance",
    Config: map[string]string{
        "stack": "go",
    },
})
```

## Development Notes

1. **Do not commit generated code** - Generated files in `api/generated/` are in `.gitignore`
2. **Regenerate after proto changes** - Run `make proto` after modifying `.proto` files
3. **Version control** - Only commit `.proto` files, not generated code
4. **CI/CD** - Include `make proto` in CI/CD pipeline before building

## Troubleshooting

### `protoc: command not found`
Install the Protocol Buffer Compiler. See Requirements section above.

### `protoc-gen-go: program not found or is not executable`
Install Go plugins:
```bash
make proto-install
```

### `cannot find package`
Make sure GOPATH/bin is in your PATH:
```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

### Generated files not found
Run code generation:
```bash
make proto
```

## References

- [Protocol Buffers Documentation](https://protobuf.dev/)
- [gRPC Go Quick Start](https://grpc.io/docs/languages/go/quickstart/)
- [Protocol Buffer Go Tutorial](https://protobuf.dev/getting-started/gotutorial/)
