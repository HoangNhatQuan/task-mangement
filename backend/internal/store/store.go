package store

import (
	"context"
	"embed"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"taskapp/internal/domain"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const taskColumns = `id, title, description, status, priority, created_at, updated_at`

// Store is the PostgreSQL-backed persistence layer for tasks.
type Store struct {
	pool *pgxpool.Pool
}

// New opens a connection pool and verifies connectivity.
func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

// Migrate applies the schema. It is idempotent (CREATE ... IF NOT EXISTS) and
// runs on every boot. The simple-query protocol is used so the multi-statement
// DDL file executes in a single round trip.
func (s *Store) Migrate(ctx context.Context) error {
	ddl, err := migrationsFS.ReadFile("migrations/0001_init.sql")
	if err != nil {
		return fmt.Errorf("read migration: %w", err)
	}
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire conn: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Conn().PgConn().Exec(ctx, string(ddl)).ReadAll(); err != nil {
		return fmt.Errorf("apply migration: %w", err)
	}
	return nil
}

// SeedIfEmpty inserts a small set of sample tasks the first time the table is
// empty, so the UI has content to render on a fresh database. Seeded rows set
// status directly; this is deliberate and bypasses the transition rules that
// govern user-driven status changes.
func (s *Store) SeedIfEmpty(ctx context.Context) error {
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM tasks`).Scan(&n); err != nil {
		return fmt.Errorf("count tasks: %w", err)
	}
	if n > 0 {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO tasks (title, description, status, priority) VALUES
		($1,$2,$3,$4),($5,$6,$7,$8),($9,$10,$11,$12),($13,$14,$15,$16),($17,$18,$19,$20)`,
		"Design task board UI", "Wireframe the list, detail, and create flows.", "in_progress", "high",
		"Set up PostgreSQL schema", "Tables, indexes, and CHECK constraints for tasks.", "done", "medium",
		"Write the API contract", "Document REST endpoints and the error shape.", "todo", "high",
		"Add search and filters", "Filter by status and priority, search by title.", "todo", "low",
		"Handle loading and error states", "Skeletons, empty states, and retryable errors.", "in_progress", "medium",
	)
	if err != nil {
		return fmt.Errorf("seed tasks: %w", err)
	}
	return nil
}

// scanTask reads a single row of taskColumns into a domain.Task. Status and
// priority are scanned as plain strings then converted, avoiding any dependency
// on driver support for named string types.
func scanTask(row pgx.Row) (domain.Task, error) {
	var t domain.Task
	var status, priority string
	if err := row.Scan(&t.ID, &t.Title, &t.Description, &status, &priority, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return domain.Task{}, err
	}
	t.Status = domain.Status(status)
	t.Priority = domain.Priority(priority)
	return t, nil
}
