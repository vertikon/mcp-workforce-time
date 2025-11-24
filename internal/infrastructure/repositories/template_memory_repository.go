// Package repositories provides repository implementations
package repositories

import (
	"context"
	"fmt"
	"sync"

	"github.com/vertikon/mcp-workforce-time/internal/domain/entities"
	"github.com/vertikon/mcp-workforce-time/internal/domain/repositories"
)

// TemplateMemoryRepository implements an in-memory template repository
type TemplateMemoryRepository struct {
	mu    sync.RWMutex
	store map[string]*entities.Template
}

// NewTemplateMemoryRepository creates a new in-memory template repository
func NewTemplateMemoryRepository() repositories.TemplateRepository {
	return &TemplateMemoryRepository{
		store: make(map[string]*entities.Template),
	}
}

// Save saves or updates a Template
func (r *TemplateMemoryRepository) Save(ctx context.Context, template *entities.Template) error {
	if template == nil {
		return fmt.Errorf("template cannot be nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.store[template.ID()] = template
	return nil
}

// FindByID finds a Template by ID
func (r *TemplateMemoryRepository) FindByID(ctx context.Context, id string) (*entities.Template, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	template, exists := r.store[id]
	if !exists {
		return nil, fmt.Errorf("template with ID %s not found", id)
	}

	return template, nil
}

// FindByName finds a Template by name
func (r *TemplateMemoryRepository) FindByName(ctx context.Context, name string) (*entities.Template, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, template := range r.store {
		if template.Name() == name {
			return template, nil
		}
	}

	return nil, fmt.Errorf("template with name %s not found", name)
}

// List lists all Templates with optional filters
func (r *TemplateMemoryRepository) List(ctx context.Context, filters *repositories.TemplateFilters) ([]*entities.Template, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var templates []*entities.Template
	for _, template := range r.store {
		// Apply filters if provided
		if filters != nil {
			if filters.Stack != "" && template.Stack().String() != filters.Stack {
				continue
			}
		}
		templates = append(templates, template)
	}

	// Apply pagination if provided
	if filters != nil {
		if filters.Offset > 0 && filters.Offset < len(templates) {
			templates = templates[filters.Offset:]
		}
		if filters.Limit > 0 && filters.Limit < len(templates) {
			templates = templates[:filters.Limit]
		}
	}

	return templates, nil
}

// Delete deletes a Template by ID
func (r *TemplateMemoryRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.store[id]; !exists {
		return fmt.Errorf("template with ID %s not found", id)
	}

	delete(r.store, id)
	return nil
}

// Exists checks if a Template exists by ID
func (r *TemplateMemoryRepository) Exists(ctx context.Context, id string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.store[id]
	return exists, nil
}
