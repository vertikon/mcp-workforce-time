package orchestrators

import (
	"context"
	"fmt"
	"time"

	"github.com/vertikon/mcp-workforce-time/internal/state/events"
	"github.com/vertikon/mcp-workforce-time/internal/state/store"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// StateOrchestrator orchestrates state management operations
type StateOrchestrator struct {
	*BaseOrchestrator
	store      store.DistributedStore
	eventStore events.EventStore
	logger     *zap.Logger
}

// NewStateOrchestrator creates a new state orchestrator
func NewStateOrchestrator(ctx context.Context, store store.DistributedStore, eventStore events.EventStore) *StateOrchestrator {
	return &StateOrchestrator{
		BaseOrchestrator: NewBaseOrchestrator(ctx),
		store:            store,
		eventStore:       eventStore,
		logger:           logger.Get(),
	}
}

// Run executes the orchestration
func (o *StateOrchestrator) Run(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	operation, ok := args["operation"].(string)
	if !ok {
		return nil, fmt.Errorf("operation is required")
	}

	switch operation {
	case "save_with_event":
		return o.saveWithEvent(ctx, args)
	case "snapshot":
		return o.createSnapshot(ctx, args)
	case "restore":
		return o.restoreFromSnapshot(ctx, args)
	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// saveWithEvent saves state and emits an event
func (o *StateOrchestrator) saveWithEvent(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	o.AddStep("acquire_lock")
	key, ok := args["key"].(string)
	if !ok || key == "" {
		o.UpdateStepStatus(0, "failed", fmt.Errorf("key is required"))
		return nil, fmt.Errorf("key is required")
	}

	acquired, err := o.store.AcquireLock(ctx, key, 30)
	if err != nil || !acquired {
		o.UpdateStepStatus(0, "failed", fmt.Errorf("failed to acquire lock"))
		return nil, fmt.Errorf("failed to acquire lock")
	}
	defer o.store.ReleaseLock(ctx, key)
	o.UpdateStepStatus(0, "completed", nil)

	o.AddStep("save_state")
	value, ok := args["value"]
	if !ok {
		o.UpdateStepStatus(1, "failed", fmt.Errorf("value is required"))
		return nil, fmt.Errorf("value is required")
	}

	state, err := o.store.Set(ctx, key, value, nil)
	if err != nil {
		o.UpdateStepStatus(1, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(1, "completed", nil)

	o.AddStep("emit_event")
	var timestamp time.Time
	if created, ok := state.Meta["created_at"].(time.Time); ok {
		timestamp = created
	} else {
		timestamp = time.Now()
	}

	event := &events.Event{
		ID:            fmt.Sprintf("event-%d", state.Version),
		Type:          events.EventTypeUpdate,
		AggregateID:   key,
		AggregateType: "state",
		Version:       int64(state.Version),
		Data:          value,
		Timestamp:     timestamp,
	}
	if err := o.eventStore.SaveEvent(ctx, event); err != nil {
		o.logger.Warn("Failed to save event", zap.Error(err))
	}
	o.UpdateStepStatus(2, "completed", nil)

	o.result.Success = true
	o.result.Data = state
	return o.result, nil
}

// createSnapshot creates a snapshot of the current state
func (o *StateOrchestrator) createSnapshot(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	o.AddStep("create_snapshot")
	if err := o.store.Snapshot(ctx); err != nil {
		o.UpdateStepStatus(0, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(0, "completed", nil)

	o.result.Success = true
	o.result.Data = map[string]interface{}{
		"snapshot_created": true,
	}
	return o.result, nil
}

// restoreFromSnapshot restores state from a snapshot
func (o *StateOrchestrator) restoreFromSnapshot(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	o.AddStep("restore_snapshot")
	snapshotID, ok := args["snapshot_id"].(string)
	if !ok || snapshotID == "" {
		o.UpdateStepStatus(0, "failed", fmt.Errorf("snapshot_id is required"))
		return nil, fmt.Errorf("snapshot_id is required")
	}

	if err := o.store.Restore(ctx, snapshotID); err != nil {
		o.UpdateStepStatus(0, "failed", err)
		return nil, err
	}
	o.UpdateStepStatus(0, "completed", nil)

	o.result.Success = true
	o.result.Data = map[string]interface{}{
		"restored":    true,
		"snapshot_id": snapshotID,
	}
	return o.result, nil
}
