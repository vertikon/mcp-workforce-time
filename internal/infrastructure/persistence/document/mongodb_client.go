// Package document provides MongoDB client implementation
package document

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// MongoDBClient implements DocumentClient using MongoDB
type MongoDBClient struct {
	uri        string
	client     *mongo.Client
	database   string
	logger     *zap.Logger
	connected  bool
	maxRetries int
	retryDelay time.Duration
}

// MongoDBConfig holds configuration for MongoDB client
type MongoDBConfig struct {
	URI            string
	Database       string
	MaxPoolSize    uint64
	MinPoolSize    uint64
	ConnectTimeout time.Duration
	SocketTimeout  time.Duration
}

// NewMongoDBClient creates a new MongoDB client
func NewMongoDBClient(config *MongoDBConfig) (DocumentClient, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	if config.URI == "" {
		config.URI = "mongodb://localhost:27017"
	}

	if config.Database == "" {
		config.Database = "mcp_hulk"
	}

	maxRetries := 3
	retryDelay := 1 * time.Second

	return &MongoDBClient{
		uri:        config.URI,
		database:   config.Database,
		logger:     logger.Get(),
		connected:  false,
		maxRetries: maxRetries,
		retryDelay: retryDelay,
	}, nil
}

// Connect connects to MongoDB
func (c *MongoDBClient) Connect(ctx context.Context) error {
	if c.connected {
		return nil
	}

	opts := options.Client().ApplyURI(c.uri)

	if c.maxRetries > 0 {
		opts.SetRetryWrites(true)
		opts.SetRetryReads(true)
	}

	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping to verify connection
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		client.Disconnect(ctx)
		return fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	c.client = client
	c.connected = true

	c.logger.Info("Connected to MongoDB",
		zap.String("uri", c.uri),
		zap.String("database", c.database),
	)

	return nil
}

// Close closes the MongoDB connection
func (c *MongoDBClient) Close() error {
	if !c.connected || c.client == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := c.client.Disconnect(ctx); err != nil {
		return fmt.Errorf("failed to disconnect from MongoDB: %w", err)
	}

	c.connected = false
	c.logger.Info("Closed MongoDB connection")

	return nil
}

// Ping checks if MongoDB is accessible
func (c *MongoDBClient) Ping(ctx context.Context) error {
	if !c.connected || c.client == nil {
		return fmt.Errorf("not connected to MongoDB")
	}

	return c.client.Ping(ctx, readpref.Primary())
}

// Insert inserts a document into a collection
func (c *MongoDBClient) Insert(ctx context.Context, collection string, document map[string]interface{}) (string, error) {
	if !c.connected || c.client == nil {
		return "", fmt.Errorf("not connected to MongoDB")
	}

	if collection == "" {
		return "", fmt.Errorf("collection name cannot be empty")
	}

	if document == nil {
		return "", fmt.Errorf("document cannot be nil")
	}

	coll := c.client.Database(c.database).Collection(collection)

	// Add timestamps if not present
	if _, exists := document["created_at"]; !exists {
		document["created_at"] = time.Now()
	}
	if _, exists := document["updated_at"]; !exists {
		document["updated_at"] = time.Now()
	}

	result, err := coll.InsertOne(ctx, document)
	if err != nil {
		return "", fmt.Errorf("failed to insert document: %w", err)
	}

	id := result.InsertedID.(primitive.ObjectID).Hex()

	c.logger.Debug("Inserted document",
		zap.String("collection", collection),
		zap.String("id", id),
	)

	return id, nil
}

// FindOne finds a single document by filter
func (c *MongoDBClient) FindOne(ctx context.Context, collection string, filter map[string]interface{}) (map[string]interface{}, error) {
	if !c.connected || c.client == nil {
		return nil, fmt.Errorf("not connected to MongoDB")
	}

	if collection == "" {
		return nil, fmt.Errorf("collection name cannot be empty")
	}

	coll := c.client.Database(c.database).Collection(collection)

	var result map[string]interface{}
	err := coll.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("document not found")
		}
		return nil, fmt.Errorf("failed to find document: %w", err)
	}

	return result, nil
}

// Find finds documents by filter
func (c *MongoDBClient) Find(ctx context.Context, collection string, filter map[string]interface{}, limit int) ([]map[string]interface{}, error) {
	if !c.connected || c.client == nil {
		return nil, fmt.Errorf("not connected to MongoDB")
	}

	if collection == "" {
		return nil, fmt.Errorf("collection name cannot be empty")
	}

	coll := c.client.Database(c.database).Collection(collection)

	opts := options.Find()
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}

	cursor, err := coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find documents: %w", err)
	}
	defer cursor.Close(ctx)

	var results []map[string]interface{}
	if err := cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("failed to decode documents: %w", err)
	}

	return results, nil
}

// Update updates documents matching a filter
func (c *MongoDBClient) Update(ctx context.Context, collection string, filter map[string]interface{}, update map[string]interface{}) (int64, error) {
	if !c.connected || c.client == nil {
		return 0, fmt.Errorf("not connected to MongoDB")
	}

	if collection == "" {
		return 0, fmt.Errorf("collection name cannot be empty")
	}

	coll := c.client.Database(c.database).Collection(collection)

	// Add updated_at timestamp
	update["$set"].(map[string]interface{})["updated_at"] = time.Now()

	result, err := coll.UpdateMany(ctx, filter, update)
	if err != nil {
		return 0, fmt.Errorf("failed to update documents: %w", err)
	}

	c.logger.Debug("Updated documents",
		zap.String("collection", collection),
		zap.Int64("modified_count", result.ModifiedCount),
	)

	return result.ModifiedCount, nil
}

// Delete deletes documents matching a filter
func (c *MongoDBClient) Delete(ctx context.Context, collection string, filter map[string]interface{}) (int64, error) {
	if !c.connected || c.client == nil {
		return 0, fmt.Errorf("not connected to MongoDB")
	}

	if collection == "" {
		return 0, fmt.Errorf("collection name cannot be empty")
	}

	coll := c.client.Database(c.database).Collection(collection)

	result, err := coll.DeleteMany(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("failed to delete documents: %w", err)
	}

	c.logger.Debug("Deleted documents",
		zap.String("collection", collection),
		zap.Int64("deleted_count", result.DeletedCount),
	)

	return result.DeletedCount, nil
}

// CreateIndex creates an index on a collection
func (c *MongoDBClient) CreateIndex(ctx context.Context, collection string, keys map[string]int) error {
	if !c.connected || c.client == nil {
		return fmt.Errorf("not connected to MongoDB")
	}

	if collection == "" {
		return fmt.Errorf("collection name cannot be empty")
	}

	coll := c.client.Database(c.database).Collection(collection)

	indexKeys := bson.D{}
	for key, direction := range keys {
		indexKeys = append(indexKeys, bson.E{Key: key, Value: direction})
	}

	indexModel := mongo.IndexModel{
		Keys: indexKeys,
	}

	_, err := coll.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}

	c.logger.Info("Created index",
		zap.String("collection", collection),
	)

	return nil
}

// IsConnected returns whether the client is connected
func (c *MongoDBClient) IsConnected() bool {
	return c.connected && c.client != nil
}
