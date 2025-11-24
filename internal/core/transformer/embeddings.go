// Package transformer implements embeddings and positional encoding for GLM-4.6
package transformer

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// EmbeddingType represents different embedding types
type EmbeddingType string

const (
	EmbeddingTypeToken      EmbeddingType = "token"
	EmbeddingTypePositional EmbeddingType = "position"
	EmbeddingTypeRotary     EmbeddingType = "rotary"
	EmbeddingTypeALiBi      EmbeddingType = "alibi"
	EmbeddingTypeLearned    EmbeddingType = "learned"
)

// EmbeddingConfig represents embedding layer configuration
type EmbeddingConfig struct {
	VocabSize        int           `json:"vocab_size"`
	HiddenSize       int           `json:"hidden_size"`
	EmbeddingType    EmbeddingType `json:"embedding_type"`
	MaxPosition      int           `json:"max_position"`
	PaddingIdx       int           `json:"padding_idx"`
	FreezeEmbeddings bool          `json:"freeze_embeddings"`
	LearnEmbeddings  bool          `json:"learn_embeddings"`
	Dropout          float64       `json:"dropout"`
}

// EmbeddingLayer implements token embeddings
type EmbeddingLayer struct {
	config EmbeddingConfig
	weight *Tensor
	bias   *Tensor
	norm   *LayerNorm
	stats  *EmbeddingStats
	mu     sync.RWMutex
}

// EmbeddingStats tracks embedding layer statistics
type EmbeddingStats struct {
	TotalLookups  int64   `json:"total_lookups"`
	AvgLookupTime float64 `json:"avg_lookup_time"`
	CacheHitRate  float64 `json:"cache_hit_rate"`
	EmbeddingNorm float64 `json:"embedding_norm"`
	LastUpdated   int64   `json:"last_updated"`
}

// NewEmbeddingLayer creates a new embedding layer
func NewEmbeddingLayer(config EmbeddingConfig) *EmbeddingLayer {
	logger.Info("Creating embedding layer",
		zap.Int("vocab_size", config.VocabSize),
		zap.Int("hidden_size", config.HiddenSize),
		zap.String("type", string(config.EmbeddingType)),
	)

	// Initialize embedding weights
	weight := t.randn(config.VocabSize, config.HiddenSize)

	// Initialize bias if not using positional bias
	bias := t.zeros(config.HiddenSize)
	if config.PaddingIdx >= 0 {
		// Zero out padding token embedding
		for i := 0; i < config.HiddenSize; i++ {
			weight.Data[config.PaddingIdx*config.HiddenSize+i] = 0.0
		}
	}

	layer := &EmbeddingLayer{
		config: config,
		weight: weight,
		bias:   bias,
		stats:  &EmbeddingStats{},
	}

	// Initialize layer normalization if needed
	if config.LearnEmbeddings {
		layer.norm = NewLayerNorm(config.HiddenSize, 1e-5)
	}

	return layer
}

// Forward performs embedding lookup
func (e *EmbeddingLayer) Forward(ctx context.Context, input *Tensor) (*Tensor, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	start := time.Now()
	defer func() {
		e.updateStats(time.Since(start))
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	switch e.config.EmbeddingType {
	case EmbeddingTypeToken:
		return e.tokenEmbedding(ctx, input)
	default:
		return e.tokenEmbedding(ctx, input)
	}
}

// tokenEmbedding performs standard token embedding lookup
func (e *EmbeddingLayer) tokenEmbedding(ctx context.Context, input *Tensor) (*Tensor, error) {
	// Simplified embedding lookup
	// In practice, this would use efficient indexing operations

	// For demonstration, create dummy output
	batchSize := 1
	if len(input.Shape) > 0 {
		batchSize = input.Shape[0]
	}

	seqLen := len(input.Data)
	if len(input.Shape) > 1 {
		seqLen = input.Shape[1]
	}

	output := t.zeros(batchSize, seqLen, e.config.HiddenSize)

	// Apply layer normalization if configured
	if e.norm != nil {
		normOutput := e.norm.Forward(ctx, output)
		if normOutput == nil {
			return nil, fmt.Errorf("layer normalization failed")
		}
		return normOutput, nil
	}

	return output, nil
}

// updateStats updates embedding statistics
func (e *EmbeddingLayer) updateStats(computationTime time.Duration) {
	e.stats.TotalLookups++
	e.stats.AvgLookupTime =
		(e.stats.AvgLookupTime*float64(e.stats.TotalLookups-1) +
			computationTime.Seconds()) / float64(e.stats.TotalLookups)
	e.stats.LastUpdated = time.Now().Unix()
}

// GetStats returns embedding statistics
func (e *EmbeddingLayer) GetStats() EmbeddingStats {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return *e.stats
}
