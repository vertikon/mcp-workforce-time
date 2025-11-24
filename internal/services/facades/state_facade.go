package facades

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-workforce-time/internal/state/store"
)

// StateFacade provides a simplified interface for state operations
type StateFacade struct {
	*BaseFacade
	store store.DistributedStore
}

// NewStateFacade creates a new state facade
func NewStateFacade(ctx context.Context, store store.DistributedStore) *StateFacade {
	return &StateFacade{
		BaseFacade: NewBaseFacade(ctx),
		store:      store,
	}
}

// Execute executes a facade operation
func (f *StateFacade) Execute(ctx context.Context, operation string, params map[string]interface{}) (interface{}, error) {
	switch operation {
	case "get":
		return f.get(ctx, params)
	case "set":
		return f.set(ctx, params)
	case "delete":
		return f.delete(ctx, params)
	case "lock":
		return f.lock(ctx, params)
	case "unlock":
		return f.unlock(ctx, params)
	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// get gets a value from state
func (f *StateFacade) get(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	key, ok := params["key"].(string)
	if !ok {
		return nil, fmt.Errorf("key is required")
	}

	state, err := f.store.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	return &FacadeResult{
		Success: true,
		Data:    state,
	}, nil
}

// set sets a value in state
func (f *StateFacade) set(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	key, ok := params["key"].(string)
	if !ok {
		return nil, fmt.Errorf("key is required")
	}

	value, ok := params["value"]
	if !ok {
		return nil, fmt.Errorf("value is required")
	}

	state, err := f.store.Set(ctx, key, value, nil)
	if err != nil {
		return nil, err
	}

	return &FacadeResult{
		Success: true,
		Data:    state,
	}, nil
}

// delete deletes a value from state
func (f *StateFacade) delete(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	key, ok := params["key"].(string)
	if !ok {
		return nil, fmt.Errorf("key is required")
	}

	err := f.store.Delete(ctx, key)
	if err != nil {
		return nil, err
	}

	return &FacadeResult{
		Success: true,
		Data:    map[string]interface{}{"deleted": true},
	}, nil
}

// lock acquires a lock
func (f *StateFacade) lock(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	key, ok := params["key"].(string)
	if !ok {
		return nil, fmt.Errorf("key is required")
	}

	ttl := 30
	if t, ok := params["ttl"].(int); ok {
		ttl = t
	}

	acquired, err := f.store.AcquireLock(ctx, key, ttl)
	if err != nil {
		return nil, err
	}

	return &FacadeResult{
		Success: true,
		Data:    map[string]interface{}{"acquired": acquired},
	}, nil
}

// unlock releases a lock
func (f *StateFacade) unlock(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	key, ok := params["key"].(string)
	if !ok {
		return nil, fmt.Errorf("key is required")
	}

	err := f.store.ReleaseLock(ctx, key)
	if err != nil {
		return nil, err
	}

	return &FacadeResult{
		Success: true,
		Data:    map[string]interface{}{"released": true},
	}, nil
}
