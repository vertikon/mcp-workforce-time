// Package transformer provides GLM-4.6 transformer architecture implementation
package transformer

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// TransformerLayer represents a single transformer layer
type TransformerLayer struct {
	attention   *MultiHeadAttention
	feedForward *FeedForwardNetwork
	layernorm1  *LayerNorm
	layernorm2  *LayerNorm
	dropout     float64
	hiddenSize  int
}

// GLMTransformer represents GLM-4.6 transformer architecture
type GLMTransformer struct {
	layers      []*TransformerLayer
	embeddings  *EmbeddingLayer
	posEncoding *PositionalEncoding
	layernorm   *LayerNorm
	config      GLMConfig
	mu          sync.RWMutex
}

// GLMConfig represents full GLM-4.6 configuration
type GLMConfig struct {
	VocabSize       int               `json:"vocab_size"`
	HiddenSize      int               `json:"hidden_size"`
	NumLayers       int               `json:"num_layers"`
	NumHeads        int               `json:"num_heads"`
	MaxSeqLen       int               `json:"max_seq_len"`
	Dropout         float64           `json:"dropout"`
	Attention       AttentionConfig   `json:"attention"`
	FeedForward     FeedForwardConfig `json:"feed_forward"`
	UseRotaryEmbeds bool              `json:"use_rotary_embeds"`
	LayerNormEps    float64           `json:"layer_norm_eps"`
}

// PositionalEncoding represents positional encoding
type PositionalEncoding struct {
	maxSeqLen  int
	hiddenSize int
	encoding   *Tensor
}

// LayerNorm implements layer normalization
type LayerNorm struct {
	weight     *Tensor
	bias       *Tensor
	eps        float64
	hiddenSize int
}

// Tensor represents a multi-dimensional tensor (simplified)
type Tensor struct {
	Data         []float64 `json:"data"`
	Shape        []int     `json:"shape"`
	RequiresGrad bool      `json:"requires_grad"`
}

// NewGLMTransformer creates a new GLM-4.6 transformer
func NewGLMTransformer(config GLMConfig) *GLMTransformer {
	logger.Info("Creating GLM-4.6 transformer",
		zap.Int("hidden_size", config.HiddenSize),
		zap.Int("num_layers", config.NumLayers),
		zap.Int("num_heads", config.NumHeads),
	)

	transformer := &GLMTransformer{
		config: config,
		layers: make([]*TransformerLayer, config.NumLayers),
		embeddings: NewEmbeddingLayer(EmbeddingConfig{
			VocabSize:     config.VocabSize,
			HiddenSize:    config.HiddenSize,
			EmbeddingType: EmbeddingTypeToken,
		}),
		posEncoding: NewPositionalEncoding(config.MaxSeqLen, config.HiddenSize),
		layernorm:   NewLayerNorm(config.HiddenSize, config.LayerNormEps),
	}

	// Create transformer layers
	for i := 0; i < config.NumLayers; i++ {
		transformer.layers[i] = NewTransformerLayer(config)
	}

	return transformer
}

// NewTransformerLayer creates a new transformer layer
func NewTransformerLayer(config GLMConfig) *TransformerLayer {
	attentionConfig := config.Attention
	if attentionConfig.NumHeads == 0 {
		attentionConfig.NumHeads = config.NumHeads
	}
	if attentionConfig.HeadDim == 0 {
		attentionConfig.HeadDim = config.HiddenSize / config.NumHeads
	}

	ffConfig := config.FeedForward
	if ffConfig.HiddenSize == 0 {
		ffConfig.HiddenSize = config.HiddenSize
	}

	return &TransformerLayer{
		attention:   NewMultiHeadAttention(attentionConfig, AttentionTypeMultiHead),
		feedForward: NewFeedForwardNetwork(ffConfig),
		layernorm1:  NewLayerNorm(config.HiddenSize, config.LayerNormEps),
		layernorm2:  NewLayerNorm(config.HiddenSize, config.LayerNormEps),
		dropout:     config.Dropout,
		hiddenSize:  config.HiddenSize,
	}
}

// NewPositionalEncoding creates positional encoding
func NewPositionalEncoding(maxSeqLen, hiddenSize int) *PositionalEncoding {
	encoding := make([]float64, maxSeqLen*hiddenSize)
	for pos := 0; pos < maxSeqLen; pos++ {
		for i := 0; i < hiddenSize; i++ {
			if i%2 == 0 {
				encoding[pos*hiddenSize+i] = math.Sin(float64(pos) / math.Pow(10000.0, float64(i)/float64(hiddenSize)))
			} else {
				encoding[pos*hiddenSize+i] = math.Cos(float64(pos) / math.Pow(10000.0, float64(i)/float64(hiddenSize)))
			}
		}
	}

	return &PositionalEncoding{
		maxSeqLen:  maxSeqLen,
		hiddenSize: hiddenSize,
		encoding:   &Tensor{Data: encoding, Shape: []int{maxSeqLen, hiddenSize}},
	}
}

// NewLayerNorm creates layer normalization
func NewLayerNorm(hiddenSize int, eps float64) *LayerNorm {
	return &LayerNorm{
		weight:     &Tensor{Data: make([]float64, hiddenSize), Shape: []int{hiddenSize}},
		bias:       &Tensor{Data: make([]float64, hiddenSize), Shape: []int{hiddenSize}},
		eps:        eps,
		hiddenSize: hiddenSize,
	}
}

// Forward performs forward pass through the transformer
func (t *GLMTransformer) Forward(ctx context.Context, input *Tensor) (*Tensor, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	// Embedding lookup
	var err error
	hidden, err := t.embeddings.Forward(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("embedding forward failed: %w", err)
	}
	if hidden == nil {
		return nil, fmt.Errorf("embedding forward returned nil")
	}

	// Add positional encoding
	hidden = t.addPositionalEncoding(hidden)

	// Pass through transformer layers
	for _, layer := range t.layers {
		var err error
		hidden, err = layer.Forward(ctx, hidden)
		if err != nil {
			return nil, fmt.Errorf("layer forward failed: %w", err)
		}
	}

	// Final layer norm
	hidden = t.layernorm.Forward(ctx, hidden)

	return hidden, nil
}

// addPositionalEncoding adds positional encoding to input
func (t *GLMTransformer) addPositionalEncoding(input *Tensor) *Tensor {
	seqLen := input.Shape[1]
	if seqLen > t.posEncoding.maxSeqLen {
		logger.Warn("Sequence length exceeds maximum positional encoding length",
			zap.Int("seq_len", seqLen),
			zap.Int("max_seq_len", t.posEncoding.maxSeqLen),
		)
		seqLen = t.posEncoding.maxSeqLen
	}

	output := make([]float64, len(input.Data))
	copy(output, input.Data)

	// Add positional encoding
	for i := 0; i < seqLen; i++ {
		for j := 0; j < t.config.HiddenSize; j++ {
			output[i*t.config.HiddenSize+j] += t.posEncoding.encoding.Data[i*t.config.HiddenSize+j]
		}
	}

	return &Tensor{Data: output, Shape: input.Shape}
}

// Forward performs forward pass through a transformer layer
func (l *TransformerLayer) Forward(ctx context.Context, input *Tensor) (*Tensor, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Self-attention with residual connection
	attnResult, err := l.attention.Forward(ctx, input, input, input, nil)
	if err != nil {
		return nil, fmt.Errorf("attention forward failed: %w", err)
	}

	// Add residual connection and layer norm
	hidden := l.add(input, attnResult.Output)
	hidden = l.layernorm1.Forward(ctx, hidden)
	if hidden == nil {
		return nil, fmt.Errorf("layer normalization failed")
	}

	// Feed-forward network with residual connection
	ffOutput, err := l.feedForward.Forward(ctx, hidden)
	if err != nil {
		return nil, fmt.Errorf("feedforward forward failed: %w", err)
	}

	// Add residual connection and final layer norm
	hidden = l.add(hidden, ffOutput)
	hidden = l.layernorm2.Forward(ctx, hidden)
	if hidden == nil {
		return nil, fmt.Errorf("layer normalization failed")
	}

	return hidden, nil
}

// add performs tensor addition
func (l *TransformerLayer) add(a, b *Tensor) *Tensor {
	if len(a.Data) != len(b.Data) {
		logger.Error("Tensor shape mismatch for addition")
		return a
	}

	output := make([]float64, len(a.Data))
	for i := range a.Data {
		output[i] = a.Data[i] + b.Data[i]
	}

	return &Tensor{Data: output, Shape: a.Shape}
}

// Forward performs layer normalization
func (ln *LayerNorm) Forward(ctx context.Context, input *Tensor) *Tensor {
	select {
	case <-ctx.Done():
		return nil
	default:
	}

	batchSize := input.Shape[0]
	seqLen := input.Shape[1]
	hiddenSize := ln.hiddenSize

	output := make([]float64, len(input.Data))

	for b := 0; b < batchSize; b++ {
		for s := 0; s < seqLen; s++ {
			offset := b*seqLen*hiddenSize + s*hiddenSize

			// Calculate mean
			mean := 0.0
			for i := 0; i < hiddenSize; i++ {
				mean += input.Data[offset+i]
			}
			mean /= float64(hiddenSize)

			// Calculate variance
			variance := 0.0
			for i := 0; i < hiddenSize; i++ {
				diff := input.Data[offset+i] - mean
				variance += diff * diff
			}
			variance /= float64(hiddenSize)

			// Normalize
			stdDev := math.Sqrt(variance + ln.eps)
			for i := 0; i < hiddenSize; i++ {
				normalized := (input.Data[offset+i] - mean) / stdDev
				output[offset+i] = normalized*ln.weight.Data[i] + ln.bias.Data[i]
			}
		}
	}

	return &Tensor{Data: output, Shape: input.Shape}
}
