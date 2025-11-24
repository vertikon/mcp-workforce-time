package converters

import (
	templatev1 "github.com/vertikon/mcp-workforce-time/api/generated/go/template/v1"
	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
)

// ToProtoCreateTemplateRequest converts DTO to protobuf request
func ToProtoCreateTemplateRequest(dto *dtos.CreateTemplateRequest) *templatev1.CreateTemplateRequest {
	if dto == nil {
		return nil
	}

	metadata := make(map[string]string)
	for k, v := range dto.Metadata {
		if str, ok := v.(string); ok {
			metadata[k] = str
		}
	}

	return &templatev1.CreateTemplateRequest{
		Name:        dto.Name,
		Description: dto.Description,
		Content:     dto.Content,
		Metadata:    metadata,
	}
}

// ToProtoUpdateTemplateRequest converts DTO to protobuf request
func ToProtoUpdateTemplateRequest(dto *dtos.UpdateTemplateRequest, id string) *templatev1.UpdateTemplateRequest {
	if dto == nil {
		return nil
	}

	metadata := make(map[string]string)
	for k, v := range dto.Metadata {
		if str, ok := v.(string); ok {
			metadata[k] = str
		}
	}

	return &templatev1.UpdateTemplateRequest{
		Id:          id,
		Name:        dto.Name,
		Description: dto.Description,
		Content:     dto.Content,
		Metadata:    metadata,
	}
}

// FromProtoTemplateResponse converts protobuf response to DTO
func FromProtoTemplateResponse(proto *templatev1.TemplateResponse) *dtos.TemplateResponse {
	if proto == nil {
		return nil
	}

	metadata := make(map[string]interface{})
	for k, v := range proto.Metadata {
		metadata[k] = v
	}

	return &dtos.TemplateResponse{
		ID:          proto.Id,
		Name:        proto.Name,
		Description: proto.Description,
		Content:     proto.Content,
		Metadata:    metadata,
		CreatedAt:   proto.CreatedAt,
		UpdatedAt:   proto.UpdatedAt,
	}
}

// ToProtoTemplateResponse converts DTO response to protobuf
func ToProtoTemplateResponse(dto *dtos.TemplateResponse) *templatev1.TemplateResponse {
	if dto == nil {
		return nil
	}

	metadata := make(map[string]string)
	for k, v := range dto.Metadata {
		if str, ok := v.(string); ok {
			metadata[k] = str
		}
	}

	return &templatev1.TemplateResponse{
		Id:          dto.ID,
		Name:        dto.Name,
		Description: dto.Description,
		Content:     dto.Content,
		Metadata:    metadata,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}

// FromProtoListTemplatesResponse converts protobuf list response to DTO slice
func FromProtoListTemplatesResponse(proto *templatev1.ListTemplatesResponse) []*dtos.TemplateResponse {
	if proto == nil || proto.Templates == nil {
		return []*dtos.TemplateResponse{}
	}

	result := make([]*dtos.TemplateResponse, 0, len(proto.Templates))
	for _, template := range proto.Templates {
		result = append(result, FromProtoTemplateResponse(template))
	}
	return result
}

// ToDTOCreateTemplateRequest converts protobuf request to DTO
func ToDTOCreateTemplateRequest(proto *templatev1.CreateTemplateRequest) *dtos.CreateTemplateRequest {
	if proto == nil {
		return nil
	}

	metadata := make(map[string]interface{})
	for k, v := range proto.Metadata {
		metadata[k] = v
	}

	return &dtos.CreateTemplateRequest{
		Name:        proto.Name,
		Description: proto.Description,
		Content:     proto.Content,
		Metadata:    metadata,
	}
}

// ToDTOUpdateTemplateRequest converts protobuf request to DTO
func ToDTOUpdateTemplateRequest(proto *templatev1.UpdateTemplateRequest) *dtos.UpdateTemplateRequest {
	if proto == nil {
		return nil
	}

	metadata := make(map[string]interface{})
	for k, v := range proto.Metadata {
		metadata[k] = v
	}

	return &dtos.UpdateTemplateRequest{
		Name:        proto.Name,
		Description: proto.Description,
		Content:     proto.Content,
		Metadata:    metadata,
	}
}
