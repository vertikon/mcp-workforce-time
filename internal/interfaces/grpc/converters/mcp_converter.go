package converters

import (
	mcpv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/mcp/v1"
	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
)

// ToProtoCreateMCPRequest converts DTO to protobuf request
func ToProtoCreateMCPRequest(dto *dtos.CreateMCPRequest) *mcpv1.CreateMCPRequest {
	if dto == nil {
		return nil
	}

	config := make(map[string]string)
	for k, v := range dto.Config {
		if str, ok := v.(string); ok {
			config[k] = str
		}
	}

	return &mcpv1.CreateMCPRequest{
		Name:        dto.Name,
		Description: dto.Description,
		Config:      config,
	}
}

// ToProtoUpdateMCPRequest converts DTO to protobuf request
func ToProtoUpdateMCPRequest(dto *dtos.UpdateMCPRequest, id string) *mcpv1.UpdateMCPRequest {
	if dto == nil {
		return nil
	}

	config := make(map[string]string)
	for k, v := range dto.Config {
		if str, ok := v.(string); ok {
			config[k] = str
		}
	}

	return &mcpv1.UpdateMCPRequest{
		Id:          id,
		Name:        dto.Name,
		Description: dto.Description,
		Config:      config,
	}
}

// ToProtoGenerateMCPRequest converts DTO to protobuf request
func ToProtoGenerateMCPRequest(dto *dtos.GenerateMCPRequest) *mcpv1.GenerateMCPRequest {
	if dto == nil {
		return nil
	}

	params := make(map[string]string)
	for k, v := range dto.Parameters {
		if str, ok := v.(string); ok {
			params[k] = str
		}
	}

	return &mcpv1.GenerateMCPRequest{
		TemplateId: dto.TemplateID,
		Parameters: params,
		OutputPath: dto.OutputPath,
	}
}

// FromProtoMCPResponse converts protobuf response to DTO
func FromProtoMCPResponse(proto *mcpv1.MCPResponse) *dtos.MCPResponse {
	if proto == nil {
		return nil
	}

	config := make(map[string]interface{})
	for k, v := range proto.Config {
		config[k] = v
	}

	return &dtos.MCPResponse{
		ID:          proto.Id,
		Name:        proto.Name,
		Description: proto.Description,
		Config:      config,
		Status:      proto.Status,
		CreatedAt:   proto.CreatedAt,
		UpdatedAt:   proto.UpdatedAt,
	}
}

// ToProtoMCPResponse converts DTO response to protobuf
func ToProtoMCPResponse(dto *dtos.MCPResponse) *mcpv1.MCPResponse {
	if dto == nil {
		return nil
	}

	config := make(map[string]string)
	for k, v := range dto.Config {
		if str, ok := v.(string); ok {
			config[k] = str
		}
	}

	return &mcpv1.MCPResponse{
		Id:          dto.ID,
		Name:        dto.Name,
		Description: dto.Description,
		Config:      config,
		Status:      dto.Status,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}

// FromProtoListMCPsResponse converts protobuf list response to DTO slice
func FromProtoListMCPsResponse(proto *mcpv1.ListMCPsResponse) []*dtos.MCPResponse {
	if proto == nil || proto.Mcps == nil {
		return []*dtos.MCPResponse{}
	}

	result := make([]*dtos.MCPResponse, 0, len(proto.Mcps))
	for _, mcp := range proto.Mcps {
		result = append(result, FromProtoMCPResponse(mcp))
	}
	return result
}

// FromProtoGenerateMCPResponse converts protobuf response to DTO
func FromProtoGenerateMCPResponse(proto *mcpv1.GenerateMCPResponse) *dtos.GenerateMCPResponse {
	if proto == nil {
		return nil
	}

	return &dtos.GenerateMCPResponse{
		JobID:  proto.JobId,
		Status: proto.Status,
	}
}

// FromProtoValidateMCPResponse converts protobuf response to DTO
func FromProtoValidateMCPResponse(proto *mcpv1.ValidateMCPResponse) *dtos.ValidateMCPResponse {
	if proto == nil {
		return nil
	}

	return &dtos.ValidateMCPResponse{
		MCPID:  proto.McpId,
		Valid:  proto.Valid,
		Errors: proto.Errors,
	}
}

// ToDTOCreateMCPRequest converts protobuf request to DTO
func ToDTOCreateMCPRequest(proto *mcpv1.CreateMCPRequest) *dtos.CreateMCPRequest {
	if proto == nil {
		return nil
	}

	config := make(map[string]interface{})
	for k, v := range proto.Config {
		config[k] = v
	}

	return &dtos.CreateMCPRequest{
		Name:        proto.Name,
		Description: proto.Description,
		Config:      config,
	}
}

// ToDTOUpdateMCPRequest converts protobuf request to DTO
func ToDTOUpdateMCPRequest(proto *mcpv1.UpdateMCPRequest) *dtos.UpdateMCPRequest {
	if proto == nil {
		return nil
	}

	config := make(map[string]interface{})
	for k, v := range proto.Config {
		config[k] = v
	}

	return &dtos.UpdateMCPRequest{
		Name:        proto.Name,
		Description: proto.Description,
		Config:      config,
	}
}

// ToDTOGenerateMCPRequest converts protobuf request to DTO
func ToDTOGenerateMCPRequest(proto *mcpv1.GenerateMCPRequest) *dtos.GenerateMCPRequest {
	if proto == nil {
		return nil
	}

	params := make(map[string]interface{})
	for k, v := range proto.Parameters {
		params[k] = v
	}

	return &dtos.GenerateMCPRequest{
		TemplateID: proto.TemplateId,
		Parameters: params,
		OutputPath: proto.OutputPath,
	}
}
