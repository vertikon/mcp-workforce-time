// Package relational provides PostgreSQL client implementation
package relational

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// PostgresClient provides PostgreSQL database operations
type PostgresClient interface {
	// Connect connects to the database
	Connect(ctx context.Context) error

	// Close closes the database connection
	Close() error

	// Ping checks if the database is accessible
	Ping(ctx context.Context) error

	// Query executes a query and returns rows
	Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)

	// QueryRow executes a query and returns a single row
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row

	// Exec executes a query without returning rows
	Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error)

	// Begin starts a transaction
	Begin(ctx context.Context) (pgx.Tx, error)

	// GetPool returns the connection pool
	GetPool() *pgxpool.Pool

	// IsConnected returns whether the client is connected
	IsConnected() bool
}

// postgresClient implements PostgresClient
type postgresClient struct {
	dsn             string
	pool            *pgxpool.Pool
	logger          *zap.Logger
	connected       bool
	maxConns        int
	minConns        int
	maxConnLifetime time.Duration
	maxConnIdleTime time.Duration
}

// PostgresConfig holds configuration for PostgreSQL client
type PostgresConfig struct {
	Host            string
	Port            int
	Database        string
	User            string
	Password        string
	SSLMode         string
	MaxConns        int
	MinConns        int
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
	ConnectTimeout  time.Duration
}

// NewPostgresClient creates a new PostgreSQL client
func NewPostgresClient(config *PostgresConfig) (PostgresClient, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	dsn := buildDSN(config)

	maxConns := config.MaxConns
	if maxConns == 0 {
		maxConns = 25
	}

	minConns := config.MinConns
	if minConns == 0 {
		minConns = 5
	}

	maxConnLifetime := config.MaxConnLifetime
	if maxConnLifetime == 0 {
		maxConnLifetime = 30 * time.Minute
	}

	maxConnIdleTime := config.MaxConnIdleTime
	if maxConnIdleTime == 0 {
		maxConnIdleTime = 5 * time.Minute
	}

	return &postgresClient{
		dsn:             dsn,
		logger:          logger.Get(),
		connected:       false,
		maxConns:        maxConns,
		minConns:        minConns,
		maxConnLifetime: maxConnLifetime,
		maxConnIdleTime: maxConnIdleTime,
	}, nil
}

// buildDSN builds a PostgreSQL connection string
func buildDSN(config *PostgresConfig) string {
	sslMode := config.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}

	port := config.Port
	if port == 0 {
		port = 5432
	}

	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host,
		port,
		config.User,
		config.Password,
		config.Database,
		sslMode,
	)
}

// Connect connects to the database
func (c *postgresClient) Connect(ctx context.Context) error {
	if c.connected {
		return nil
	}

	config, err := pgxpool.ParseConfig(c.dsn)
	if err != nil {
		return fmt.Errorf("failed to parse DSN: %w", err)
	}

	config.MaxConns = int32(c.maxConns)
	config.MinConns = int32(c.minConns)
	config.MaxConnLifetime = c.maxConnLifetime
	config.MaxConnIdleTime = c.maxConnIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return fmt.Errorf("failed to ping database: %w", err)
	}

	c.pool = pool
	c.connected = true

	c.logger.Info("Connected to PostgreSQL",
		zap.String("host", config.ConnConfig.Host),
		zap.String("database", config.ConnConfig.Database),
		zap.Int("max_conns", c.maxConns),
	)

	return nil
}

// Close closes the database connection
func (c *postgresClient) Close() error {
	if !c.connected {
		return nil
	}

	if c.pool != nil {
		c.pool.Close()
	}

	c.connected = false
	c.logger.Info("Closed PostgreSQL connection")

	return nil
}

// Ping checks if the database is accessible
func (c *postgresClient) Ping(ctx context.Context) error {
	if !c.connected || c.pool == nil {
		return fmt.Errorf("not connected to database")
	}

	return c.pool.Ping(ctx)
}

// Query executes a query and returns rows
func (c *postgresClient) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	if !c.connected || c.pool == nil {
		return nil, fmt.Errorf("not connected to database")
	}

	c.logger.Debug("Executing query",
		zap.String("sql", sql),
		zap.Int("arg_count", len(args)),
	)

	return c.pool.Query(ctx, sql, args...)
}

// QueryRow executes a query and returns a single row
func (c *postgresClient) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	if !c.connected || c.pool == nil {
		// Return a row that will error on Scan
		return &errorRow{err: fmt.Errorf("not connected to database")}
	}

	c.logger.Debug("Executing query row",
		zap.String("sql", sql),
		zap.Int("arg_count", len(args)),
	)

	return c.pool.QueryRow(ctx, sql, args...)
}

// Exec executes a query without returning rows
func (c *postgresClient) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	if !c.connected || c.pool == nil {
		return pgconn.CommandTag{}, fmt.Errorf("not connected to database")
	}

	c.logger.Debug("Executing command",
		zap.String("sql", sql),
		zap.Int("arg_count", len(args)),
	)

	return c.pool.Exec(ctx, sql, args...)
}

// Begin starts a transaction
func (c *postgresClient) Begin(ctx context.Context) (pgx.Tx, error) {
	if !c.connected || c.pool == nil {
		return nil, fmt.Errorf("not connected to database")
	}

	c.logger.Debug("Beginning transaction")

	return c.pool.Begin(ctx)
}

// GetPool returns the connection pool
func (c *postgresClient) GetPool() *pgxpool.Pool {
	return c.pool
}

// IsConnected returns whether the client is connected
func (c *postgresClient) IsConnected() bool {
	return c.connected && c.pool != nil
}

// errorRow is a helper type for returning errors from QueryRow when not connected
type errorRow struct {
	err error
}

func (e *errorRow) Scan(dest ...interface{}) error {
	return e.err
}

// Migrate executes database migrations
func Migrate(ctx context.Context, client PostgresClient, migrations []string) error {
	if client == nil {
		return fmt.Errorf("client cannot be nil")
	}

	if len(migrations) == 0 {
		return nil
	}

	tx, err := client.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	for i, migration := range migrations {
		if _, err := tx.Exec(ctx, migration); err != nil {
			return fmt.Errorf("failed to execute migration %d: %w", i+1, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit migrations: %w", err)
	}

	return nil
}

// HealthCheck performs a health check on the database
func HealthCheck(ctx context.Context, client PostgresClient) error {
	if client == nil {
		return fmt.Errorf("client cannot be nil")
	}

	if err := client.Ping(ctx); err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	// Simple query to verify database is responsive
	row := client.QueryRow(ctx, "SELECT 1")
	var result int
	if err := row.Scan(&result); err != nil {
		return fmt.Errorf("health check query failed: %w", err)
	}

	return nil
}
