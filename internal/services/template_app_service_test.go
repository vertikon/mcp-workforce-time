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
)

// MockTemplateRepository is a mock implementation of TemplateRepository
type MockTemplateRepository struct {
	mock.Mock
}

func (m *MockTemplateRepository) Save(ctx context.Context, template *entities.Template) error {
	args := m.Called(ctx, template)
	return args.Error(0)
}

func (m *MockTemplateRepository) FindByID(ctx context.Context, id string) (*entities.Template, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Template), args.Error(1)
}

func (m *MockTemplateRepository) FindByName(ctx context.Context, name string) (*entities.Template, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Template), args.Error(1)
}

func (m *MockTemplateRepository) List(ctx context.Context, filters *repositories.TemplateFilters) ([]*entities.Template, error) {
	args := m.Called(ctx, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Template), args.Error(1)
}

func (m *MockTemplateRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTemplateRepository) Exists(ctx context.Context, id string) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}

func TestTemplateAppService_CreateTemplate(t *testing.T) {
	tests := []struct {
		name    string
		req     *dtos.CreateTemplateRequest
		setup   func(*MockTemplateRepository)
		wantErr bool
	}{
		{
			name: "successful creation",
			req: &dtos.CreateTemplateRequest{
				Name:        "test-template",
				Description: "Test template",
				Content:     "template content",
				Metadata:    map[string]interface{}{"stack": "go-premium"},
			},
			setup: func(repo *MockTemplateRepository) {
				repo.On("Save", mock.Anything, mock.AnythingOfType("*entities.Template")).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "missing name",
			req: &dtos.CreateTemplateRequest{
				Name: "",
			},
			setup:   func(*MockTemplateRepository) {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockTemplateRepository)
			tt.setup(repo)

			service := NewTemplateAppService(repo)
			result, err := service.CreateTemplate(context.Background(), tt.req)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.req.Name, result.Name)
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestTemplateAppService_ListTemplates(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*MockTemplateRepository)
		wantErr bool
		wantLen int
	}{
		{
			name: "successful list",
			setup: func(repo *MockTemplateRepository) {
				stack, _ := value_objects.NewStackType("go-premium")
				t1, _ := entities.NewTemplate("t1", "desc1", stack, "content1")
				t2, _ := entities.NewTemplate("t2", "desc2", stack, "content2")
				repo.On("List", mock.Anything, mock.AnythingOfType("*repositories.TemplateFilters")).Return([]*entities.Template{t1, t2}, nil)
			},
			wantErr: false,
			wantLen: 2,
		},
		{
			name: "empty list",
			setup: func(repo *MockTemplateRepository) {
				repo.On("List", mock.Anything, mock.AnythingOfType("*repositories.TemplateFilters")).Return([]*entities.Template{}, nil)
			},
			wantErr: false,
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockTemplateRepository)
			tt.setup(repo)

			service := NewTemplateAppService(repo)
			result, err := service.ListTemplates(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Len(t, result, tt.wantLen)
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestTemplateAppService_GetTemplate(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		setup   func(*MockTemplateRepository)
		wantErr bool
	}{
		{
			name: "successful retrieval",
			id:   "test-id",
			setup: func(repo *MockTemplateRepository) {
				stack, _ := value_objects.NewStackType("go-premium")
				template, _ := entities.NewTemplate("test", "desc", stack, "content")
				repo.On("FindByID", mock.Anything, "test-id").Return(template, nil)
			},
			wantErr: false,
		},
		{
			name: "not found",
			id:   "nonexistent",
			setup: func(repo *MockTemplateRepository) {
				repo.On("FindByID", mock.Anything, "nonexistent").Return(nil, errors.New("not found"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockTemplateRepository)
			tt.setup(repo)

			service := NewTemplateAppService(repo)
			result, err := service.GetTemplate(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.NotEmpty(t, result.ID)
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestTemplateAppService_DeleteTemplate(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		setup   func(*MockTemplateRepository)
		wantErr bool
	}{
		{
			name: "successful deletion",
			id:   "test-id",
			setup: func(repo *MockTemplateRepository) {
				repo.On("Exists", mock.Anything, "test-id").Return(true, nil)
				repo.On("Delete", mock.Anything, "test-id").Return(nil)
			},
			wantErr: false,
		},
		{
			name: "not found",
			id:   "nonexistent",
			setup: func(repo *MockTemplateRepository) {
				repo.On("Exists", mock.Anything, "nonexistent").Return(false, nil)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockTemplateRepository)
			tt.setup(repo)

			service := NewTemplateAppService(repo)
			err := service.DeleteTemplate(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			repo.AssertExpectations(t)
		})
	}
}
