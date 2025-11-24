package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/vertikon/mcp-workforce-time/internal/application/dtos"
	"github.com/vertikon/mcp-workforce-time/internal/domain/entities"
	"github.com/vertikon/mcp-workforce-time/internal/domain/repositories"
	"github.com/vertikon/mcp-workforce-time/internal/domain/value_objects"
	"github.com/vertikon/mcp-workforce-time/internal/mcp/generators"
	"github.com/vertikon/mcp-workforce-time/internal/mcp/validators"
)

// MockMCPRepository is a mock implementation of MCPRepository
type MockMCPRepository struct {
	mock.Mock
}

func (m *MockMCPRepository) Save(ctx context.Context, mcp *entities.MCP) error {
	args := m.Called(ctx, mcp)
	return args.Error(0)
}

func (m *MockMCPRepository) FindByID(ctx context.Context, id string) (*entities.MCP, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.MCP), args.Error(1)
}

func (m *MockMCPRepository) FindByName(ctx context.Context, name string) (*entities.MCP, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.MCP), args.Error(1)
}

func (m *MockMCPRepository) List(ctx context.Context, filters *repositories.MCPFilters) ([]*entities.MCP, error) {
	args := m.Called(ctx, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.MCP), args.Error(1)
}

func (m *MockMCPRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockMCPRepository) Exists(ctx context.Context, id string) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}

// MockGenerator is a mock implementation of Generator
type MockGenerator struct {
	mock.Mock
}

func (m *MockGenerator) Generate(ctx interface{}, req generators.GenerateRequest) (*generators.GenerateResult, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*generators.GenerateResult), args.Error(1)
}

func (m *MockGenerator) GetStack() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockGenerator) GetName() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockGenerator) Validate() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockGenerator) GetTemplateFilesInfo() ([]map[string]interface{}, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

// MockValidator is a mock implementation of Validator
type MockValidator struct {
	mock.Mock
}

func (m *MockValidator) Validate(ctx context.Context, obj interface{}) (*validators.ValidationResult, error) {
	args := m.Called(ctx, obj)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*validators.ValidationResult), args.Error(1)
}

func (m *MockValidator) Name() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockValidator) Description() string {
	args := m.Called()
	return args.String(0)
}

func TestMCPAppService_CreateMCP(t *testing.T) {
	tests := []struct {
		name    string
		req     *dtos.CreateMCPRequest
		setup   func(*MockMCPRepository, *MockGenerator, *MockValidator)
		wantErr bool
	}{
		{
			name: "successful creation",
			req: &dtos.CreateMCPRequest{
				Name:        "test-mcp",
				Description: "Test MCP",
				Config:      map[string]interface{}{"stack": "go-premium"},
			},
			setup: func(mcpRepo *MockMCPRepository, gen *MockGenerator, val *MockValidator) {
				mcpRepo.On("Save", mock.Anything, mock.AnythingOfType("*entities.MCP")).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "missing name",
			req: &dtos.CreateMCPRequest{
				Name: "",
			},
			setup:   func(*MockMCPRepository, *MockGenerator, *MockValidator) {},
			wantErr: true,
		},
		{
			name: "repository error",
			req: &dtos.CreateMCPRequest{
				Name:        "test-mcp",
				Description: "Test MCP",
			},
			setup: func(mcpRepo *MockMCPRepository, gen *MockGenerator, val *MockValidator) {
				// Save will be called but return error
				mcpRepo.On("Save", mock.Anything, mock.AnythingOfType("*entities.MCP")).Return(errors.New("db error")).Maybe()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mcpRepo := new(MockMCPRepository)
			gen := new(MockGenerator)
			val := new(MockValidator)
			tt.setup(mcpRepo, gen, val)

			service := NewMCPAppService(mcpRepo, gen, val)
			result, err := service.CreateMCP(context.Background(), tt.req)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.req.Name, result.Name)
			}

			mcpRepo.AssertExpectations(t)
		})
	}
}

func TestMCPAppService_GetMCP(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		setup   func(*MockMCPRepository)
		wantErr bool
	}{
		{
			name: "successful retrieval",
			id:   "test-id",
			setup: func(mcpRepo *MockMCPRepository) {
				stack, _ := value_objects.NewStackType("go-premium")
				mcp, _ := entities.NewMCP("test", "desc", stack)
				mcpRepo.On("FindByID", mock.Anything, "test-id").Return(mcp, nil)
			},
			wantErr: false,
		},
		{
			name: "not found",
			id:   "nonexistent",
			setup: func(mcpRepo *MockMCPRepository) {
				mcpRepo.On("FindByID", mock.Anything, "nonexistent").Return(nil, errors.New("not found"))
			},
			wantErr: true,
		},
		{
			name:    "empty ID",
			id:      "",
			setup:   func(*MockMCPRepository) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mcpRepo := new(MockMCPRepository)
			gen := new(MockGenerator)
			val := new(MockValidator)
			tt.setup(mcpRepo)

			service := NewMCPAppService(mcpRepo, gen, val)
			result, err := service.GetMCP(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.NotEmpty(t, result.ID)
			}

			mcpRepo.AssertExpectations(t)
		})
	}
}

func TestMCPAppService_ListMCPs(t *testing.T) {
	tests := []struct {
		name    string
		limit   string
		offset  string
		setup   func(*MockMCPRepository)
		wantErr bool
		wantLen int
	}{
		{
			name:   "successful list",
			limit:  "10",
			offset: "0",
			setup: func(mcpRepo *MockMCPRepository) {
				stack, _ := value_objects.NewStackType("go-premium")
				mcp1, _ := entities.NewMCP("mcp1", "desc1", stack)
				mcp2, _ := entities.NewMCP("mcp2", "desc2", stack)
				mcpRepo.On("List", mock.Anything, mock.AnythingOfType("*repositories.MCPFilters")).Return([]*entities.MCP{mcp1, mcp2}, nil)
			},
			wantErr: false,
			wantLen: 2,
		},
		{
			name:   "empty list",
			limit:  "10",
			offset: "0",
			setup: func(mcpRepo *MockMCPRepository) {
				mcpRepo.On("List", mock.Anything, mock.AnythingOfType("*repositories.MCPFilters")).Return([]*entities.MCP{}, nil)
			},
			wantErr: false,
			wantLen: 0,
		},
		{
			name:   "repository error",
			limit:  "10",
			offset: "0",
			setup: func(mcpRepo *MockMCPRepository) {
				mcpRepo.On("List", mock.Anything, mock.AnythingOfType("*repositories.MCPFilters")).Return(nil, errors.New("db error"))
			},
			wantErr: true,
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mcpRepo := new(MockMCPRepository)
			gen := new(MockGenerator)
			val := new(MockValidator)
			tt.setup(mcpRepo)

			service := NewMCPAppService(mcpRepo, gen, val)
			result, err := service.ListMCPs(context.Background(), tt.limit, tt.offset)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Len(t, result, tt.wantLen)
			}

			mcpRepo.AssertExpectations(t)
		})
	}
}

func TestMCPAppService_DeleteMCP(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		setup   func(*MockMCPRepository)
		wantErr bool
	}{
		{
			name: "successful deletion",
			id:   "test-id",
			setup: func(mcpRepo *MockMCPRepository) {
				mcpRepo.On("Exists", mock.Anything, "test-id").Return(true, nil)
				mcpRepo.On("Delete", mock.Anything, "test-id").Return(nil)
			},
			wantErr: false,
		},
		{
			name: "not found",
			id:   "nonexistent",
			setup: func(mcpRepo *MockMCPRepository) {
				mcpRepo.On("Exists", mock.Anything, "nonexistent").Return(false, nil)
			},
			wantErr: true,
		},
		{
			name:    "empty ID",
			id:      "",
			setup:   func(*MockMCPRepository) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mcpRepo := new(MockMCPRepository)
			gen := new(MockGenerator)
			val := new(MockValidator)
			tt.setup(mcpRepo)

			service := NewMCPAppService(mcpRepo, gen, val)
			err := service.DeleteMCP(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mcpRepo.AssertExpectations(t)
		})
	}
}

func TestMCPAppService_ValidateMCP(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		setup     func(*MockMCPRepository, *MockValidator)
		wantErr   bool
		wantValid bool
	}{
		{
			name: "valid MCP",
			id:   "test-id",
			setup: func(mcpRepo *MockMCPRepository, val *MockValidator) {
				stack, _ := value_objects.NewStackType("go-premium")
				mcp, _ := entities.NewMCP("test", "desc", stack)
				mcpRepo.On("FindByID", mock.Anything, "test-id").Return(mcp, nil)
				val.On("Validate", mock.Anything, mcp).Return(&validators.ValidationResult{Valid: true}, nil)
			},
			wantErr:   false,
			wantValid: true,
		},
		{
			name: "not found",
			id:   "nonexistent",
			setup: func(mcpRepo *MockMCPRepository, val *MockValidator) {
				mcpRepo.On("FindByID", mock.Anything, "nonexistent").Return(nil, errors.New("not found"))
			},
			wantErr:   false,
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mcpRepo := new(MockMCPRepository)
			gen := new(MockGenerator)
			val := new(MockValidator)
			tt.setup(mcpRepo, val)

			service := NewMCPAppService(mcpRepo, gen, val)
			result, err := service.ValidateMCP(context.Background(), tt.id)

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.wantValid, result.Valid)

			mcpRepo.AssertExpectations(t)
			val.AssertExpectations(t)
		})
	}
}
