# NATS Subjects Documentation

Este documento descreve todos os subjects NATS utilizados no MCP-HULK para comunicação entre serviços.

## Visão Geral

O MCP-HULK utiliza NATS JetStream para comunicação assíncrona entre componentes. Os subjects seguem o padrão hierárquico do NATS.

## Convenções de Nomenclatura

- **Formato:** `mcp-workforce-time.<componente>.<ação>.<recurso>`
- **Exemplo:** `mcp-workforce-time.state.update.mcp`
- **Wildcards:** `*` para qualquer palavra, `>` para qualquer sufixo

## Subjects por Componente

### State Management (B3)

#### Estado de MCPs
- `mcp-workforce-time.state.mcp.create` - Criação de novo MCP
- `mcp-workforce-time.state.mcp.update` - Atualização de MCP existente
- `mcp-workforce-time.state.mcp.delete` - Exclusão de MCP
- `mcp-workforce-time.state.mcp.snapshot` - Criação de snapshot de estado

#### Eventos de Estado
- `mcp-workforce-time.state.events.>` - Todos os eventos de estado
- `mcp-workforce-time.state.events.mcp` - Eventos relacionados a MCPs
- `mcp-workforce-time.state.events.template` - Eventos relacionados a templates
- `mcp-workforce-time.state.events.deployment` - Eventos relacionados a deployments

#### Cache
- `mcp-workforce-time.state.cache.invalidate` - Invalidação de cache
- `mcp-workforce-time.state.cache.update` - Atualização de cache

### MCP Protocol (B2)

#### Operações MCP
- `mcp-workforce-time.mcp.generate` - Geração de projeto MCP
- `mcp-workforce-time.mcp.validate` - Validação de projeto MCP
- `mcp-workforce-time.mcp.deploy` - Deploy de projeto MCP
- `mcp-workforce-time.mcp.status` - Status de operações MCP

#### Handlers
- `mcp-workforce-time.mcp.handlers.>` - Todos os handlers MCP
- `mcp-workforce-time.mcp.handlers.tools` - Handlers de tools
- `mcp-workforce-time.mcp.handlers.resources` - Handlers de resources

### AI Layer (B6)

#### Operações de IA
- `mcp-workforce-time.ai.chat` - Requisições de chat
- `mcp-workforce-time.ai.rag` - Operações de RAG
- `mcp-workforce-time.ai.memory` - Operações de memória
- `mcp-workforce-time.ai.finetune` - Operações de fine-tuning

#### Modelos
- `mcp-workforce-time.ai.models.>` - Operações com modelos
- `mcp-workforce-time.ai.models.load` - Carregamento de modelo
- `mcp-workforce-time.ai.models.unload` - Descarregamento de modelo

### Infrastructure (B7)

#### Mensageria
- `mcp-workforce-time.infrastructure.messaging.>` - Mensagens de infraestrutura
- `mcp-workforce-time.infrastructure.storage.>` - Operações de storage
- `mcp-workforce-time.infrastructure.compute.>` - Operações de compute

### Services Layer (B15)

#### Orquestração
- `mcp-workforce-time.services.orchestration.>` - Operações de orquestração
- `mcp-workforce-time.services.workflows.>` - Workflows de serviços

### Monitoring (B14)

#### Métricas
- `mcp-workforce-time.monitoring.metrics.>` - Publicação de métricas
- `mcp-workforce-time.monitoring.alerts` - Alertas do sistema

#### Health Checks
- `mcp-workforce-time.monitoring.health.>` - Health checks de componentes

## Padrões de Uso

### Request/Response
Para operações síncronas, use o padrão request/reply do NATS:
- **Request:** `mcp-workforce-time.<componente>.<ação>`
- **Reply:** `_INBOX.<unique-id>`

### Pub/Sub
Para eventos assíncronos:
- **Publisher:** Publica em `mcp-workforce-time.<componente>.<evento>`
- **Subscriber:** Subscreve em `mcp-workforce-time.<componente>.<evento>` ou `mcp-workforce-time.<componente>.>` para múltiplos eventos

### JetStream
Para garantia de entrega e persistência:
- **Stream:** `MCP_HULK_STREAM`
- **Consumer:** `mcp-workforce-time-consumer-<componente>`

## Exemplos de Uso

### Publicar Evento de Criação de MCP
```go
nc.Publish("mcp-workforce-time.state.mcp.create", data)
```

### Subscrever a Todos os Eventos de Estado
```go
nc.Subscribe("mcp-workforce-time.state.events.>", handler)
```

### Request/Response para Validação
```go
msg, err := nc.Request("mcp-workforce-time.mcp.validate", data, timeout)
```

## Segurança

- Todos os subjects são prefixados com `mcp-workforce-time.` para evitar conflitos
- Use autenticação NATS para proteger os subjects
- Considere usar JetStream para operações críticas que requerem garantia de entrega

## Manutenção

Este documento deve ser atualizado sempre que novos subjects forem adicionados ao sistema.

**Última atualização:** 2025-11-18

