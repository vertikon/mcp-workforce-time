// Package repositories provides repository implementations
package repositories

import (
	"context"
	"fmt"
	"sync"

	"github.com/vertikon/mcp-workforce-time/internal/domain/entities"
	"github.com/vertikon/mcp-workforce-time/internal/domain/repositories"
)

// MCPMemoryRepository implements an in-memory MCP repository
type MCPMemoryRepository struct {
	mu    sync.RWMutex
	store map[string]*entities.MCP
}

// NewMCPMemoryRepository creates a new in-memory MCP repository
func NewMCPMemoryRepository() repositories.MCPRepository {
	return &MCPMemoryRepository{
		store: make(map[string]*entities.MCP),
	}
}

// Save saves or updates an MCP
func (r *MCPMemoryRepository) Save(ctx context.Context, mcp *entities.MCP) error {
	if mcp == nil {
		return fmt.Errorf("MCP cannot be nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.store[mcp.ID()] = mcp
	return nil
}

// FindByID finds an MCP by ID
func (r *MCPMemoryRepository) FindByID(ctx context.Context, id string) (*entities.MCP, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	mcp, exists := r.store[id]
	if !exists {
		return nil, fmt.Errorf("MCP with ID %s not found", id)
	}

	return mcp, nil
}

// FindByName finds an MCP by name
func (r *MCPMemoryRepository) FindByName(ctx context.Context, name string) (*entities.MCP, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, mcp := range r.store {
		if mcp.Name() == name {
			return mcp, nil
		}
	}

	return nil, fmt.Errorf("MCP with name %s not found", name)
}

// List lists all MCPs with optional filters
func (r *MCPMemoryRepository) List(ctx context.Context, filters *repositories.MCPFilters) ([]*entities.MCP, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var mcps []*entities.MCP
	for _, mcp := range r.store {
		// Apply filters if provided
		if filters != nil {
			if filters.Stack != "" && mcp.Stack().String() != filters.Stack {
				continue
			}
			if filters.HasContext && !mcp.HasContext() {
				continue
			}
		}
		mcps = append(mcps, mcp)
	}

	// Apply pagination if provided
	if filters != nil {
		if filters.Offset > 0 && filters.Offset < len(mcps) {
			mcps = mcps[filters.Offset:]
		}
		if filters.Limit > 0 && filters.Limit < len(mcps) {
			mcps = mcps[:filters.Limit]
		}
	}

	return mcps, nil
}

// Delete deletes an MCP by ID
func (r *MCPMemoryRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.store[id]; !exists {
		return fmt.Errorf("MCP with ID %s not found", id)
	}

	delete(r.store, id)
	return nil
}

// Exists checks if an MCP exists by ID
func (r *MCPMemoryRepository) Exists(ctx context.Context, id string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.store[id]
	return exists, nil
}
