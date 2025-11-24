# Guia Completo de gRPC - MCP-HULK

## Visão Geral

O MCP-HULK implementa uma API gRPC completa usando Protocol Buffers (protobuf) para comunicação type-safe entre serviços. Esta implementação completa o **GAP-2** do projeto.

## Arquitetura

```
┌─────────────┐
│   Cliente   │
│   gRPC      │
└──────┬──────┘
       │
       │ gRPC (protobuf)
       │
┌──────▼──────────────────────────────────────┐
│         gRPC Server                          │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐ │
│  │   MCP    │  │    AI    │  │ Template │ │
│  │  Server  │  │  Server  │  │  Server  │ │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘ │
│       │             │              │        │
│  ┌────▼─────────────▼──────────────▼─────┐  │
│  │      Converters (protobuf <-> DTO)    │  │
│  └────┬──────────────────────────────────┘  │
│       │                                      │
│  ┌────▼──────────────────────────────────┐  │
│  │      Application Services             │  │
│  └───────────────────────────────────────┘  │
└──────────────────────────────────────────────┘
```

## Serviços Implementados

### 1. MCPService (`mcp.proto`)

Gerencia operações de MCP (Model Context Protocol).

**RPCs:**
- `CreateMCP` - Criar novo MCP
- `ListMCPs` - Listar MCPs com paginação
- `GetMCP` - Obter MCP por ID
- `UpdateMCP` - Atualizar MCP existente
- `DeleteMCP` - Deletar MCP
- `GenerateMCP` - Gerar MCP a partir de template
- `ValidateMCP` - Validar MCP

**Exemplo:**
```go
client := mcpv1.NewMCPServiceClient(conn)
resp, err := client.CreateMCP(ctx, &mcpv1.CreateMCPRequest{
    Name:        "my-mcp",
    Description: "Description",
    Config:      map[string]string{"stack": "go"},
})
```

### 2. AIService (`ai.proto`)

Fornece operações de IA como chat, geração e embeddings.

**RPCs:**
- `Chat` - Chat completion
- `Generate` - Geração de texto
- `Embed` - Geração de embeddings
- `ListModels` - Listar modelos disponíveis

**Exemplo:**
```go
client := aiv1.NewAIServiceClient(conn)
resp, err := client.Chat(ctx, &aiv1.ChatRequest{
    Message:     "Hello",
    Model:       "glm-4.6-z.ai",
    Temperature: 0.7,
})
```

### 3. TemplateService (`template.proto`)

Gerencia templates de MCP.

**RPCs:**
- `CreateTemplate` - Criar template
- `ListTemplates` - Listar templates
- `GetTemplate` - Obter template por ID
- `UpdateTemplate` - Atualizar template
- `DeleteTemplate` - Deletar template

### 4. MonitoringService (`monitoring.proto`)

Fornece métricas, health checks e status do sistema.

**RPCs:**
- `GetMetrics` - Obter métricas do sistema
- `GetHealth` - Verificar saúde do sistema
- `GetStatus` - Obter status do sistema

## Estrutura de Arquivos

```
api/
├── proto/                    # Definições protobuf
│   ├── mcp.proto
│   ├── ai.proto
│   ├── template.proto
│   └── monitoring.proto
└── generated/go/              # Código gerado (não commitado)
    ├── mcp/v1/
    ├── ai/v1/
    ├── template/v1/
    └── monitoring/v1/

internal/interfaces/grpc/
├── converters/               # Conversores protobuf <-> DTO
│   ├── mcp_converter.go
│   ├── ai_converter.go
│   ├── template_converter.go
│   └── monitoring_converter.go
├── mcp_grpc_server.go        # Servidor MCP
├── ai_grpc_server.go         # Servidor AI
├── template_grpc_server.go   # Servidor Template
└── monitoring_grpc_server.go # Servidor Monitoring
```

## Geração de Código

### Pré-requisitos

1. **protoc** (Protocol Buffer Compiler)
   ```bash
   # Windows (já instalado em E:\vertikon\.ecosistema-claude\ferramentas\protobuf\bin)
   # macOS
   brew install protobuf
   
   # Linux
   apt-get install protobuf-compiler
   ```

2. **Plugins Go**
   ```bash
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   ```

### Gerar Código

**Windows (PowerShell):**
```powershell
.\scripts\generate-proto.ps1
```

**Linux/macOS:**
```bash
make proto
# ou
./scripts/generate-proto.sh
```

**Instalar plugins:**
```bash
make proto-install
```

## Conversores

Os conversores fazem a ponte entre tipos protobuf e DTOs da aplicação:

- **ToProto*** - Converte DTO → Protobuf (para requests)
- **FromProto*** - Converte Protobuf → DTO (para responses)
- **ToDTO*** - Converte Protobuf → DTO (para requests)
- **ToProto***Response - Converte DTO → Protobuf (para responses)

## Configuração do Servidor

```go
import (
    "github.com/vertikon/mcp-workforce-time/internal/interfaces/grpc"
    "google.golang.org/grpc"
)

// Criar servidor gRPC
grpcServer := grpc.NewServer()

// Registrar serviços
mcpServer := grpc.NewMCPServer(mcpService)
mcpServer.RegisterService(grpcServer)

aiServer := grpc.NewAIServer(aiService)
aiServer.RegisterService(grpcServer)

// ... outros serviços

// Iniciar servidor
lis, _ := net.Listen("tcp", ":50051")
grpcServer.Serve(lis)
```

## Cliente gRPC

Veja exemplo completo em `examples/grpc_client/main.go`.

```go
// Criar conexão
conn, err := grpc.NewClient("localhost:50051", 
    grpc.WithTransportCredentials(insecure.NewCredentials()))
defer conn.Close()

// Criar cliente
client := mcpv1.NewMCPServiceClient(conn)

// Fazer chamada
resp, err := client.CreateMCP(ctx, &mcpv1.CreateMCPRequest{
    Name: "example",
})
```

## Segurança

### Produção

Para produção, use TLS:

```go
creds, err := credentials.NewClientTLSFromFile("cert.pem", "")
conn, err := grpc.NewClient("server:50051", 
    grpc.WithTransportCredentials(creds))
```

### Autenticação

Implemente interceptors para autenticação:

```go
grpcServer := grpc.NewServer(
    grpc.UnaryInterceptor(authInterceptor),
)
```

## Monitoramento

Os serviços gRPC são monitorados através do MonitoringService:

- Métricas de latência
- Contadores de requisições
- Health checks automáticos

## Troubleshooting

### Erro: "no required module provides package"

Execute:
```bash
go mod tidy
```

### Erro: "protoc not found"

Instale protoc e adicione ao PATH:
```bash
# Windows
$env:Path += ";E:\vertikon\.ecosistema-claude\ferramentas\protobuf\bin"
```

### Erro: "protoc-gen-go not found"

Instale os plugins:
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

## Referências

- [Protocol Buffers](https://protobuf.dev/)
- [gRPC Go](https://grpc.io/docs/languages/go/)
- [API README](../api/README.md)

