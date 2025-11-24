package main

import (
	"context"
	"fmt"
	"log"
	"time"

	aiv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/ai/v1"
	mcpv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/mcp/v1"
	monitoringv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/monitoring/v1"
	templatev1 "github.com/vertikon/mcp-workforce-time/api/generated/go/template/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	serverAddress = "localhost:50051"
)

func main() {
	// Criar conexão gRPC
	conn, err := grpc.NewClient(serverAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Println("=== Exemplo de Cliente gRPC para MCP-HULK ===")

	// Exemplo 1: MCP Service
	exampleMCPService(ctx, conn)

	// Exemplo 2: AI Service
	exampleAIService(ctx, conn)

	// Exemplo 3: Template Service
	exampleTemplateService(ctx, conn)

	// Exemplo 4: Monitoring Service
	exampleMonitoringService(ctx, conn)
}

// exampleMCPService demonstra o uso do MCP Service
func exampleMCPService(ctx context.Context, conn *grpc.ClientConn) {
	fmt.Println("--- MCP Service Examples ---")

	mcpClient := mcpv1.NewMCPServiceClient(conn)

	// Criar MCP
	createResp, err := mcpClient.CreateMCP(ctx, &mcpv1.CreateMCPRequest{
		Name:        "example-mcp",
		Description: "MCP de exemplo criado via gRPC",
		Config: map[string]string{
			"stack": "go",
			"path":  "/tmp/example-mcp",
		},
	})
	if err != nil {
		log.Printf("Erro ao criar MCP: %v", err)
	} else {
		fmt.Printf("✓ MCP criado: ID=%s, Name=%s\n", createResp.Id, createResp.Name)
	}

	// Listar MCPs
	listResp, err := mcpClient.ListMCPs(ctx, &mcpv1.ListMCPsRequest{
		Limit:  "10",
		Offset: "0",
	})
	if err != nil {
		log.Printf("Erro ao listar MCPs: %v", err)
	} else {
		fmt.Printf("✓ Total de MCPs: %d\n", listResp.Total)
		for i, mcp := range listResp.Mcps {
			if i < 3 { // Mostrar apenas os 3 primeiros
				fmt.Printf("  - %s: %s\n", mcp.Id, mcp.Name)
			}
		}
	}

	// Validar MCP (se tiver ID)
	if createResp != nil && createResp.Id != "" {
		validateResp, err := mcpClient.ValidateMCP(ctx, &mcpv1.ValidateMCPRequest{
			Id: createResp.Id,
		})
		if err != nil {
			log.Printf("Erro ao validar MCP: %v", err)
		} else {
			fmt.Printf("✓ Validação: Valid=%v, Errors=%d\n", validateResp.Valid, len(validateResp.Errors))
		}
	}

	fmt.Println()
}

// exampleAIService demonstra o uso do AI Service
func exampleAIService(ctx context.Context, conn *grpc.ClientConn) {
	fmt.Println("--- AI Service Examples ---")

	aiClient := aiv1.NewAIServiceClient(conn)

	// Chat
	chatResp, err := aiClient.Chat(ctx, &aiv1.ChatRequest{
		Message:     "Olá, como você está?",
		Model:       "glm-4.6-z.ai",
		Temperature: 0.7,
		Context:     []string{"Contexto adicional"},
		Metadata: map[string]string{
			"source": "grpc-client-example",
		},
	})
	if err != nil {
		log.Printf("Erro no chat: %v", err)
	} else {
		fmt.Printf("✓ Chat Response: %s\n", truncateString(chatResp.Response, 100))
		fmt.Printf("  Model: %s, Tokens: %d\n", chatResp.Model, chatResp.Tokens)
	}

	// Generate
	generateResp, err := aiClient.Generate(ctx, &aiv1.GenerateRequest{
		Prompt:      "Explique o que é gRPC em uma frase.",
		Model:       "glm-4.6-z.ai",
		Temperature: 0.5,
		MaxTokens:   100,
	})
	if err != nil {
		log.Printf("Erro na geração: %v", err)
	} else {
		fmt.Printf("✓ Generate Response: %s\n", truncateString(generateResp.Content, 100))
	}

	// List Models
	modelsResp, err := aiClient.ListModels(ctx, &aiv1.ListModelsRequest{})
	if err != nil {
		log.Printf("Erro ao listar modelos: %v", err)
	} else {
		fmt.Printf("✓ Modelos disponíveis: %d\n", len(modelsResp.Models))
		for i, model := range modelsResp.Models {
			if i < 5 { // Mostrar apenas os 5 primeiros
				fmt.Printf("  - %s\n", model)
			}
		}
	}

	fmt.Println()
}

// exampleTemplateService demonstra o uso do Template Service
func exampleTemplateService(ctx context.Context, conn *grpc.ClientConn) {
	fmt.Println("--- Template Service Examples ---")

	templateClient := templatev1.NewTemplateServiceClient(conn)

	// Criar Template
	createResp, err := templateClient.CreateTemplate(ctx, &templatev1.CreateTemplateRequest{
		Name:        "example-template",
		Description: "Template de exemplo",
		Content:     "package main\n\nfunc main() {\n\t// Template content\n}",
		Metadata: map[string]string{
			"stack": "go",
			"type":  "basic",
		},
	})
	if err != nil {
		log.Printf("Erro ao criar template: %v", err)
	} else {
		fmt.Printf("✓ Template criado: ID=%s, Name=%s\n", createResp.Id, createResp.Name)
	}

	// Listar Templates
	listResp, err := templateClient.ListTemplates(ctx, &templatev1.ListTemplatesRequest{})
	if err != nil {
		log.Printf("Erro ao listar templates: %v", err)
	} else {
		fmt.Printf("✓ Total de templates: %d\n", listResp.Total)
		for i, template := range listResp.Templates {
			if i < 3 { // Mostrar apenas os 3 primeiros
				fmt.Printf("  - %s: %s\n", template.Id, template.Name)
			}
		}
	}

	fmt.Println()
}

// exampleMonitoringService demonstra o uso do Monitoring Service
func exampleMonitoringService(ctx context.Context, conn *grpc.ClientConn) {
	fmt.Println("--- Monitoring Service Examples ---")

	monitoringClient := monitoringv1.NewMonitoringServiceClient(conn)

	// Get Metrics
	metricsResp, err := monitoringClient.GetMetrics(ctx, &monitoringv1.GetMetricsRequest{})
	if err != nil {
		log.Printf("Erro ao obter métricas: %v", err)
	} else {
		fmt.Printf("✓ Métricas obtidas em: %s\n", metricsResp.Timestamp)
		if metricsResp.System != nil {
			fmt.Printf("  Goroutines: %d, CPU Cores: %d\n", metricsResp.System.Goroutines, metricsResp.System.CpuCores)
		}
		if metricsResp.Memory != nil {
			fmt.Printf("  Memória Alocada: %.2f MB\n", metricsResp.Memory.AllocMb)
		}
	}

	// Get Health
	healthResp, err := monitoringClient.GetHealth(ctx, &monitoringv1.GetHealthRequest{})
	if err != nil {
		log.Printf("Erro ao verificar saúde: %v", err)
	} else {
		fmt.Printf("✓ Status de Saúde: %s\n", healthResp.Status)
		fmt.Printf("  Uptime: %s\n", healthResp.Uptime)
		if healthResp.Components != nil {
			fmt.Printf("  Componentes: %d total, %d saudáveis\n",
				healthResp.Components.Total, healthResp.Components.Healthy)
		}
	}

	// Get Status
	statusResp, err := monitoringClient.GetStatus(ctx, &monitoringv1.GetStatusRequest{})
	if err != nil {
		log.Printf("Erro ao obter status: %v", err)
	} else {
		fmt.Printf("✓ Status do Sistema: %s\n", statusResp.Status)
		fmt.Printf("  Versão: %s, Uptime: %s\n", statusResp.Version, statusResp.Uptime)
		if statusResp.System != nil {
			fmt.Printf("  Go Version: %s\n", statusResp.System.GoVersion)
		}
	}

	fmt.Println()
}

// truncateString trunca uma string se for muito longa
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
