package grpc

import (
	"context"

	templatev1 "github.com/vertikon/mcp-workforce-time/api/generated/go/template/v1"
	"github.com/vertikon/mcp-workforce-time/internal/interfaces/grpc/converters"
	"github.com/vertikon/mcp-workforce-time/internal/services"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TemplateServer implements gRPC server for template operations
type TemplateServer struct {
	templatev1.UnimplementedTemplateServiceServer
	templateService *services.TemplateAppService
	logger          *zap.Logger
}

// NewTemplateServer creates a new template gRPC server
func NewTemplateServer(templateService *services.TemplateAppService) *TemplateServer {
	return &TemplateServer{
		templateService: templateService,
		logger:          logger.WithContext(nil),
	}
}

// RegisterService registers the template service with gRPC server
func (s *TemplateServer) RegisterService(grpcServer *grpc.Server) {
	templatev1.RegisterTemplateServiceServer(grpcServer, s)
	s.logger.Info("Template gRPC service registered")
}

// Name returns the service name
func (s *TemplateServer) Name() string {
	return "TemplateService"
}

// CreateTemplate handles CreateTemplate gRPC request
func (s *TemplateServer) CreateTemplate(ctx context.Context, req *templatev1.CreateTemplateRequest) (*templatev1.TemplateResponse, error) {
	s.logger.Info("CreateTemplate gRPC call", zap.String("name", req.Name))

	dtoReq := converters.ToDTOCreateTemplateRequest(req)
	if err := dtoReq.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	dtoResp, err := s.templateService.CreateTemplate(ctx, dtoReq)
	if err != nil {
		s.logger.Error("Failed to create template", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return converters.ToProtoTemplateResponse(dtoResp), nil
}

// ListTemplates handles ListTemplates gRPC request
func (s *TemplateServer) ListTemplates(ctx context.Context, req *templatev1.ListTemplatesRequest) (*templatev1.ListTemplatesResponse, error) {
	s.logger.Info("ListTemplates gRPC call")

	templates, err := s.templateService.ListTemplates(ctx)
	if err != nil {
		s.logger.Error("Failed to list templates", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	protoTemplates := make([]*templatev1.TemplateResponse, 0, len(templates))
	for _, template := range templates {
		protoTemplates = append(protoTemplates, converters.ToProtoTemplateResponse(template))
	}

	return &templatev1.ListTemplatesResponse{
		Templates: protoTemplates,
		Total:     int32(len(protoTemplates)),
	}, nil
}

// GetTemplate handles GetTemplate gRPC request
func (s *TemplateServer) GetTemplate(ctx context.Context, req *templatev1.GetTemplateRequest) (*templatev1.TemplateResponse, error) {
	s.logger.Info("GetTemplate gRPC call", zap.String("id", req.Id))

	template, err := s.templateService.GetTemplate(ctx, req.Id)
	if err != nil {
		s.logger.Error("Failed to get template", zap.Error(err), zap.String("id", req.Id))
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return converters.ToProtoTemplateResponse(template), nil
}

// UpdateTemplate handles UpdateTemplate gRPC request
func (s *TemplateServer) UpdateTemplate(ctx context.Context, req *templatev1.UpdateTemplateRequest) (*templatev1.TemplateResponse, error) {
	s.logger.Info("UpdateTemplate gRPC call", zap.String("id", req.Id))

	dtoReq := converters.ToDTOUpdateTemplateRequest(req)
	if err := dtoReq.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	template, err := s.templateService.UpdateTemplate(ctx, req.Id, dtoReq)
	if err != nil {
		s.logger.Error("Failed to update template", zap.Error(err), zap.String("id", req.Id))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return converters.ToProtoTemplateResponse(template), nil
}

// DeleteTemplate handles DeleteTemplate gRPC request
func (s *TemplateServer) DeleteTemplate(ctx context.Context, req *templatev1.DeleteTemplateRequest) (*templatev1.DeleteTemplateResponse, error) {
	s.logger.Info("DeleteTemplate gRPC call", zap.String("id", req.Id))

	err := s.templateService.DeleteTemplate(ctx, req.Id)
	if err != nil {
		s.logger.Error("Failed to delete template", zap.Error(err), zap.String("id", req.Id))
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &templatev1.DeleteTemplateResponse{
		Success: true,
		Message: "Template deleted successfully",
	}, nil
}
