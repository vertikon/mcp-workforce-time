// Package knowledge provides knowledge store implementations
package knowledge

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// InMemoryKnowledgeStore is an in-memory implementation of KnowledgeStore
type InMemoryKnowledgeStore struct {
	documents  map[string]*Document
	embeddings map[string]*Embedding
	mu         sync.RWMutex
	logger     *zap.Logger
}

// NewInMemoryKnowledgeStore creates a new in-memory knowledge store
func NewInMemoryKnowledgeStore() *InMemoryKnowledgeStore {
	return &InMemoryKnowledgeStore{
		documents:  make(map[string]*Document),
		embeddings: make(map[string]*Embedding),
		logger:     logger.Get(),
	}
}

// AddDocument adds a document to the knowledge base
func (s *InMemoryKnowledgeStore) AddDocument(ctx context.Context, doc *Document) error {
	if doc == nil {
		return fmt.Errorf("document cannot be nil")
	}

	if doc.ID == "" {
		doc.ID = uuid.New().String()
	}

	if doc.CreatedAt.IsZero() {
		doc.CreatedAt = time.Now()
	}

	doc.UpdatedAt = time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()

	s.documents[doc.ID] = doc
	s.logger.Info("Document added",
		zap.String("document_id", doc.ID),
		zap.Int("content_length", len(doc.Content)),
	)

	return nil
}

// GetDocument retrieves a document by ID
func (s *InMemoryKnowledgeStore) GetDocument(ctx context.Context, id string) (*Document, error) {
	if id == "" {
		return nil, fmt.Errorf("document ID cannot be empty")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	doc, exists := s.documents[id]
	if !exists {
		return nil, fmt.Errorf("document not found: %s", id)
	}

	// Return a copy to prevent external modifications
	return &Document{
		ID:        doc.ID,
		Content:   doc.Content,
		Metadata:  copyMetadata(doc.Metadata),
		CreatedAt: doc.CreatedAt,
		UpdatedAt: doc.UpdatedAt,
	}, nil
}

// UpdateDocument updates an existing document
func (s *InMemoryKnowledgeStore) UpdateDocument(ctx context.Context, doc *Document) error {
	if doc == nil {
		return fmt.Errorf("document cannot be nil")
	}

	if doc.ID == "" {
		return fmt.Errorf("document ID cannot be empty")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.documents[doc.ID]; !exists {
		return fmt.Errorf("document not found: %s", doc.ID)
	}

	doc.UpdatedAt = time.Now()
	s.documents[doc.ID] = doc

	s.logger.Info("Document updated",
		zap.String("document_id", doc.ID),
	)

	return nil
}

// DeleteDocument deletes a document by ID
func (s *InMemoryKnowledgeStore) DeleteDocument(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("document ID cannot be empty")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.documents[id]; !exists {
		return fmt.Errorf("document not found: %s", id)
	}

	delete(s.documents, id)
	delete(s.embeddings, id)

	s.logger.Info("Document deleted",
		zap.String("document_id", id),
	)

	return nil
}

// ListDocuments lists all documents with optional filters
func (s *InMemoryKnowledgeStore) ListDocuments(ctx context.Context, filters map[string]interface{}) ([]*Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	documents := make([]*Document, 0, len(s.documents))
	for _, doc := range s.documents {
		if matchesFilters(doc, filters) {
			documents = append(documents, &Document{
				ID:        doc.ID,
				Content:   doc.Content,
				Metadata:  copyMetadata(doc.Metadata),
				CreatedAt: doc.CreatedAt,
				UpdatedAt: doc.UpdatedAt,
			})
		}
	}

	return documents, nil
}

// AddEmbedding adds an embedding for a document
func (s *InMemoryKnowledgeStore) AddEmbedding(ctx context.Context, embedding *Embedding) error {
	if embedding == nil {
		return fmt.Errorf("embedding cannot be nil")
	}

	if embedding.DocumentID == "" {
		return fmt.Errorf("document ID cannot be empty")
	}

	if len(embedding.Vector) == 0 {
		return fmt.Errorf("embedding vector cannot be empty")
	}

	if embedding.CreatedAt.IsZero() {
		embedding.CreatedAt = time.Now()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Verify document exists
	if _, exists := s.documents[embedding.DocumentID]; !exists {
		return fmt.Errorf("document not found: %s", embedding.DocumentID)
	}

	s.embeddings[embedding.DocumentID] = embedding

	s.logger.Info("Embedding added",
		zap.String("document_id", embedding.DocumentID),
		zap.Int("dimension", embedding.Dimension),
	)

	return nil
}

// GetEmbedding retrieves an embedding by document ID
func (s *InMemoryKnowledgeStore) GetEmbedding(ctx context.Context, documentID string) (*Embedding, error) {
	if documentID == "" {
		return nil, fmt.Errorf("document ID cannot be empty")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	embedding, exists := s.embeddings[documentID]
	if !exists {
		return nil, fmt.Errorf("embedding not found for document: %s", documentID)
	}

	// Return a copy
	return &Embedding{
		DocumentID: embedding.DocumentID,
		Vector:     copyVector(embedding.Vector),
		Dimension:  embedding.Dimension,
		Model:      embedding.Model,
		CreatedAt:  embedding.CreatedAt,
	}, nil
}

// Search performs a vector similarity search using cosine similarity
func (s *InMemoryKnowledgeStore) Search(ctx context.Context, queryVector []float64, options *SearchOptions) ([]*SearchResult, error) {
	if len(queryVector) == 0 {
		return nil, fmt.Errorf("query vector cannot be empty")
	}

	if options == nil {
		options = &SearchOptions{
			Limit:     10,
			Threshold: 0.0,
		}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	results := make([]*SearchResult, 0)

	for docID, embedding := range s.embeddings {
		if len(embedding.Vector) != len(queryVector) {
			continue // Skip if dimensions don't match
		}

		score := cosineSimilarity(queryVector, embedding.Vector)

		if score >= options.Threshold {
			doc := s.documents[docID]
			if doc == nil {
				continue
			}

			result := &SearchResult{
				Document: &Document{
					ID:        doc.ID,
					Content:   doc.Content,
					Metadata:  copyMetadata(doc.Metadata),
					CreatedAt: doc.CreatedAt,
					UpdatedAt: doc.UpdatedAt,
				},
				Score: score,
			}

			if options.IncludeEmbedding {
				result.Embedding = &Embedding{
					DocumentID: embedding.DocumentID,
					Vector:     copyVector(embedding.Vector),
					Dimension:  embedding.Dimension,
					Model:      embedding.Model,
					CreatedAt:  embedding.CreatedAt,
				}
			}

			results = append(results, result)
		}
	}

	// Sort by score (descending)
	sortResultsByScore(results)

	// Apply limit
	if options.Limit > 0 && len(results) > options.Limit {
		results = results[:options.Limit]
	}

	return results, nil
}

// SearchByText performs a text-based search (requires embedding generation)
// This is a placeholder - actual implementation would require an embedder
func (s *InMemoryKnowledgeStore) SearchByText(ctx context.Context, query string, options *SearchOptions) ([]*SearchResult, error) {
	return nil, fmt.Errorf("SearchByText requires an embedder - use RAGPipeline.Retrieve instead")
}

// Helper functions

func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0.0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0.0
	}

	return dotProduct / (sqrt(normA) * sqrt(normB))
}

func sqrt(x float64) float64 {
	// Simple square root approximation
	if x == 0 {
		return 0
	}
	if x < 0 {
		return 0
	}

	// Newton's method
	guess := x / 2
	for i := 0; i < 10; i++ {
		guess = (guess + x/guess) / 2
	}
	return guess
}

func sortResultsByScore(results []*SearchResult) {
	// Simple bubble sort (for small result sets)
	n := len(results)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if results[j].Score < results[j+1].Score {
				results[j], results[j+1] = results[j+1], results[j]
			}
		}
	}
}

func copyMetadata(src map[string]interface{}) map[string]interface{} {
	if src == nil {
		return nil
	}
	dst := make(map[string]interface{})
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func copyVector(src []float64) []float64 {
	if src == nil {
		return nil
	}
	dst := make([]float64, len(src))
	copy(dst, src)
	return dst
}

func matchesFilters(doc *Document, filters map[string]interface{}) bool {
	if filters == nil || len(filters) == 0 {
		return true
	}

	for key, value := range filters {
		if doc.Metadata != nil {
			if docValue, exists := doc.Metadata[key]; exists {
				if docValue != value {
					return false
				}
			} else {
				return false
			}
		} else {
			return false
		}
	}

	return true
}
