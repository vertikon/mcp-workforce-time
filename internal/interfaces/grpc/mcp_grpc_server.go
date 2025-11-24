package grpc

import (
	"context"

	mcpv1 "github.com/vertikon/mcp-workforce-time/api/generated/go/mcp/v1"
	"github.com/vertikon/mcp-workforce-time/internal/interfaces/grpc/converters"
	"github.com/vertikon/mcp-workforce-time/internal/services"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MCPServer implements gRPC server for MCP operations
type MCPServer struct {
	mcpv1.UnimplementedMCPServiceServer
	mcpService *services.MCPAppService
	logger     *zap.Logger
}

// NewMCPServer creates a new MCP gRPC server
func NewMCPServer(mcpService *services.MCPAppService) *MCPServer {
	return &MCPServer{
		mcpService: mcpService,
		logger:     logger.WithContext(nil),
	}
}

// RegisterService registers the MCP service with gRPC server
func (s *MCPServer) RegisterService(grpcServer *grpc.Server) {
	mcpv1.RegisterMCPServiceServer(grpcServer, s)
	s.logger.Info("MCP gRPC service registered")
}

// Name returns the service name
func (s *MCPServer) Name() string {
	return "MCPService"
}

// CreateMCP handles CreateMCP gRPC request
func (s *MCPServer) CreateMCP(ctx context.Context, req *mcpv1.CreateMCPRequest) (*mcpv1.MCPResponse, error) {
	s.logger.Info("CreateMCP gRPC call", zap.String("name", req.Name))

	dtoReq := converters.ToDTOCreateMCPRequest(req)
	if err := dtoReq.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	dtoResp, err := s.mcpService.CreateMCP(ctx, dtoReq)
	if err != nil {
		s.logger.Error("Failed to create MCP", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return converters.ToProtoMCPResponse(dtoResp), nil
}

// ListMCPs handles ListMCPs gRPC request
func (s *MCPServer) ListMCPs(ctx context.Context, req *mcpv1.ListMCPsRequest) (*mcpv1.ListMCPsResponse, error) {
	s.logger.Info("ListMCPs gRPC call")

	mcps, err := s.mcpService.ListMCPs(ctx, req.Limit, req.Offset)
	if err != nil {
		s.logger.Error("Failed to list MCPs", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	protoMcps := make([]*mcpv1.MCPResponse, 0, len(mcps))
	for _, mcp := range mcps {
		protoMcps = append(protoMcps, converters.ToProtoMCPResponse(mcp))
	}

	return &mcpv1.ListMCPsResponse{
		Mcps:  protoMcps,
		Total: int32(len(protoMcps)),
	}, nil
}

// GetMCP handles GetMCP gRPC request
func (s *MCPServer) GetMCP(ctx context.Context, req *mcpv1.GetMCPRequest) (*mcpv1.MCPResponse, error) {
	s.logger.Info("GetMCP gRPC call", zap.String("id", req.Id))

	mcp, err := s.mcpService.GetMCP(ctx, req.Id)
	if err != nil {
		s.logger.Error("Failed to get MCP", zap.Error(err), zap.String("id", req.Id))
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return converters.ToProtoMCPResponse(mcp), nil
}

// UpdateMCP handles UpdateMCP gRPC request
func (s *MCPServer) UpdateMCP(ctx context.Context, req *mcpv1.UpdateMCPRequest) (*mcpv1.MCPResponse, error) {
	s.logger.Info("UpdateMCP gRPC call", zap.String("id", req.Id))

	dtoReq := converters.ToDTOUpdateMCPRequest(req)
	if err := dtoReq.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	mcp, err := s.mcpService.UpdateMCP(ctx, req.Id, dtoReq)
	if err != nil {
		s.logger.Error("Failed to update MCP", zap.Error(err), zap.String("id", req.Id))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return converters.ToProtoMCPResponse(mcp), nil
}

// DeleteMCP handles DeleteMCP gRPC request
func (s *MCPServer) DeleteMCP(ctx context.Context, req *mcpv1.DeleteMCPRequest) (*mcpv1.DeleteMCPResponse, error) {
	s.logger.Info("DeleteMCP gRPC call", zap.String("id", req.Id))

	err := s.mcpService.DeleteMCP(ctx, req.Id)
	if err != nil {
		s.logger.Error("Failed to delete MCP", zap.Error(err), zap.String("id", req.Id))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &mcpv1.DeleteMCPResponse{
		Success: true,
		Message: "MCP deleted successfully",
	}, nil
}

// GenerateMCP handles GenerateMCP gRPC request
func (s *MCPServer) GenerateMCP(ctx context.Context, req *mcpv1.GenerateMCPRequest) (*mcpv1.GenerateMCPResponse, error) {
	s.logger.Info("GenerateMCP gRPC call", zap.String("template_id", req.TemplateId))

	dtoReq := converters.ToDTOGenerateMCPRequest(req)
	if err := dtoReq.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	dtoResp, err := s.mcpService.GenerateMCP(ctx, dtoReq)
	if err != nil {
		s.logger.Error("Failed to generate MCP", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &mcpv1.GenerateMCPResponse{
		JobId:  dtoResp.JobID,
		Status: dtoResp.Status,
	}, nil
}

// ValidateMCP handles ValidateMCP gRPC request
func (s *MCPServer) ValidateMCP(ctx context.Context, req *mcpv1.ValidateMCPRequest) (*mcpv1.ValidateMCPResponse, error) {
	s.logger.Info("ValidateMCP gRPC call", zap.String("id", req.Id))

	dtoResp, err := s.mcpService.ValidateMCP(ctx, req.Id)
	if err != nil {
		s.logger.Error("Failed to validate MCP", zap.Error(err), zap.String("id", req.Id))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &mcpv1.ValidateMCPResponse{
		McpId:  dtoResp.MCPID,
		Valid:  dtoResp.Valid,
		Errors: dtoResp.Errors,
	}, nil
}
