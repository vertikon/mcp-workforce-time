package converters

import (
	aiv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/ai/v1"
	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
)

// ToProtoChatRequest converts DTO to protobuf request
func ToProtoChatRequest(dto *dtos.ChatRequest) *aiv1.ChatRequest {
	if dto == nil {
		return nil
	}

	metadata := make(map[string]string)
	for k, v := range dto.Metadata {
		if str, ok := v.(string); ok {
			metadata[k] = str
		}
	}

	return &aiv1.ChatRequest{
		Message:     dto.Message,
		Context:     dto.Context,
		Model:       dto.Model,
		Temperature: dto.Temperature,
		Metadata:    metadata,
	}
}

// ToDTOChatRequest converts protobuf request to DTO
func ToDTOChatRequest(proto *aiv1.ChatRequest) *dtos.ChatRequest {
	if proto == nil {
		return nil
	}

	metadata := make(map[string]interface{})
	for k, v := range proto.Metadata {
		metadata[k] = v
	}

	return &dtos.ChatRequest{
		Message:     proto.Message,
		Context:     proto.Context,
		Model:       proto.Model,
		Temperature: proto.Temperature,
		Metadata:    metadata,
	}
}

// ToProtoChatResponse converts DTO response to protobuf
func ToProtoChatResponse(dto *dtos.ChatResponse) *aiv1.ChatResponse {
	if dto == nil {
		return nil
	}

	metadata := make(map[string]string)
	for k, v := range dto.Metadata {
		if str, ok := v.(string); ok {
			metadata[k] = str
		}
	}

	return &aiv1.ChatResponse{
		Response: dto.Response,
		Model:    dto.Model,
		Tokens:   int32(dto.Tokens),
		Metadata: metadata,
	}
}

// FromProtoChatResponse converts protobuf response to DTO
func FromProtoChatResponse(proto *aiv1.ChatResponse) *dtos.ChatResponse {
	if proto == nil {
		return nil
	}

	metadata := make(map[string]interface{})
	for k, v := range proto.Metadata {
		metadata[k] = v
	}

	return &dtos.ChatResponse{
		Response: proto.Response,
		Model:    proto.Model,
		Tokens:   int(proto.Tokens),
		Metadata: metadata,
	}
}

// ToDTOGenerateRequest converts protobuf request to DTO
func ToDTOGenerateRequest(proto *aiv1.GenerateRequest) *dtos.GenerateRequest {
	if proto == nil {
		return nil
	}

	metadata := make(map[string]interface{})
	for k, v := range proto.Metadata {
		metadata[k] = v
	}

	return &dtos.GenerateRequest{
		Prompt:      proto.Prompt,
		Model:       proto.Model,
		Temperature: proto.Temperature,
		MaxTokens:   int(proto.MaxTokens),
		Metadata:    metadata,
	}
}

// ToProtoGenerateRequest converts DTO to protobuf request
func ToProtoGenerateRequest(dto *dtos.GenerateRequest) *aiv1.GenerateRequest {
	if dto == nil {
		return nil
	}

	metadata := make(map[string]string)
	for k, v := range dto.Metadata {
		if str, ok := v.(string); ok {
			metadata[k] = str
		}
	}

	return &aiv1.GenerateRequest{
		Prompt:      dto.Prompt,
		Model:       dto.Model,
		Temperature: dto.Temperature,
		MaxTokens:   int32(dto.MaxTokens),
		Metadata:    metadata,
	}
}

// ToProtoGenerateResponse converts DTO response to protobuf
func ToProtoGenerateResponse(dto *dtos.GenerateResponse) *aiv1.GenerateResponse {
	if dto == nil {
		return nil
	}

	metadata := make(map[string]string)
	for k, v := range dto.Metadata {
		if str, ok := v.(string); ok {
			metadata[k] = str
		}
	}

	return &aiv1.GenerateResponse{
		Content:  dto.Content,
		Model:    dto.Model,
		Tokens:   int32(dto.Tokens),
		Metadata: metadata,
	}
}

// FromProtoGenerateResponse converts protobuf response to DTO
func FromProtoGenerateResponse(proto *aiv1.GenerateResponse) *dtos.GenerateResponse {
	if proto == nil {
		return nil
	}

	metadata := make(map[string]interface{})
	for k, v := range proto.Metadata {
		metadata[k] = v
	}

	return &dtos.GenerateResponse{
		Content:  proto.Content,
		Model:    proto.Model,
		Tokens:   int(proto.Tokens),
		Metadata: metadata,
	}
}

// ToDTOEmbedRequest converts protobuf request to DTO
func ToDTOEmbedRequest(proto *aiv1.EmbedRequest) *dtos.EmbedRequest {
	if proto == nil {
		return nil
	}

	metadata := make(map[string]interface{})
	for k, v := range proto.Metadata {
		metadata[k] = v
	}

	return &dtos.EmbedRequest{
		Text:     proto.Text,
		Model:    proto.Model,
		Metadata: metadata,
	}
}

// ToProtoEmbedRequest converts DTO to protobuf request
func ToProtoEmbedRequest(dto *dtos.EmbedRequest) *aiv1.EmbedRequest {
	if dto == nil {
		return nil
	}

	metadata := make(map[string]string)
	for k, v := range dto.Metadata {
		if str, ok := v.(string); ok {
			metadata[k] = str
		}
	}

	return &aiv1.EmbedRequest{
		Text:     dto.Text,
		Model:    dto.Model,
		Metadata: metadata,
	}
}

// ToProtoEmbedResponse converts DTO response to protobuf
func ToProtoEmbedResponse(dto *dtos.EmbedResponse) *aiv1.EmbedResponse {
	if dto == nil {
		return nil
	}

	metadata := make(map[string]string)
	for k, v := range dto.Metadata {
		if str, ok := v.(string); ok {
			metadata[k] = str
		}
	}

	// Convert []float64 from DTO to []float64 for proto
	embedding := make([]float64, len(dto.Embedding))
	copy(embedding, dto.Embedding)

	return &aiv1.EmbedResponse{
		Embedding: embedding,
		Model:     dto.Model,
		Metadata:  metadata,
	}
}

// FromProtoEmbedResponse converts protobuf response to DTO
func FromProtoEmbedResponse(proto *aiv1.EmbedResponse) *dtos.EmbedResponse {
	if proto == nil {
		return nil
	}

	metadata := make(map[string]interface{})
	for k, v := range proto.Metadata {
		metadata[k] = v
	}

	// Convert []float64 from proto to []float64 for DTO
	embedding := make([]float64, len(proto.Embedding))
	copy(embedding, proto.Embedding)

	return &dtos.EmbedResponse{
		Embedding: embedding,
		Model:     proto.Model,
		Metadata:  metadata,
	}
}

// FromProtoListModelsResponse converts protobuf response to DTO
func FromProtoListModelsResponse(proto *aiv1.ListModelsResponse) []string {
	if proto == nil || proto.Models == nil {
		return []string{}
	}
	return proto.Models
}
