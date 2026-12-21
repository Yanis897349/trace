package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yanis897349/trace/apps/api/internal/core"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(ctx context.Context, dsn string) (*Store, error) {
	if strings.HasPrefix(dsn, "file:") {
		path := strings.TrimPrefix(strings.Split(dsn, "?")[0], "file:")
		if path != "" && path != ":memory:" {
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				return nil, err
			}
		}
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate(ctx context.Context) error {
	stmts := []string{
		`PRAGMA foreign_keys=ON`,
		`CREATE TABLE IF NOT EXISTS documents (
			id TEXT PRIMARY KEY,
			file_name TEXT NOT NULL,
			content_type TEXT NOT NULL,
			file_hash TEXT NOT NULL,
			file_path TEXT NOT NULL,
			status TEXT NOT NULL,
			error_message TEXT NOT NULL DEFAULT '',
			chunk_count INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			created_by TEXT NOT NULL,
			updated_by TEXT NOT NULL
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_documents_file_hash ON documents(file_hash)`,
		`CREATE INDEX IF NOT EXISTS ix_documents_status ON documents(status)`,
		`CREATE TABLE IF NOT EXISTS chunks (
			id TEXT PRIMARY KEY,
			document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
			strategy TEXT NOT NULL,
			ordinal INTEGER NOT NULL,
			heading TEXT NOT NULL DEFAULT '',
			text TEXT NOT NULL,
			token_count INTEGER NOT NULL,
			created_at TEXT NOT NULL,
			created_by TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS ix_chunks_document_id ON chunks(document_id)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_chunks_document_strategy_ordinal ON chunks(document_id, strategy, ordinal)`,
		`CREATE TABLE IF NOT EXISTS question_runs (
			id TEXT PRIMARY KEY,
			question TEXT NOT NULL,
			answer TEXT NOT NULL,
			citations_json TEXT NOT NULL,
			latency_json TEXT NOT NULL,
			created_at TEXT NOT NULL,
			created_by TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS eval_datasets (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			created_by TEXT NOT NULL,
			updated_by TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS eval_cases (
			id TEXT PRIMARY KEY,
			dataset_id TEXT NOT NULL REFERENCES eval_datasets(id) ON DELETE CASCADE,
			question TEXT NOT NULL,
			reference_answer TEXT NOT NULL,
			expected_document_ids TEXT NOT NULL,
			expected_chunk_ids TEXT NOT NULL,
			created_at TEXT NOT NULL,
			created_by TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS ix_eval_cases_dataset_id ON eval_cases(dataset_id)`,
		`CREATE TABLE IF NOT EXISTS eval_runs (
			id TEXT PRIMARY KEY,
			dataset_id TEXT NOT NULL REFERENCES eval_datasets(id) ON DELETE CASCADE,
			strategy TEXT NOT NULL,
			top_k INTEGER NOT NULL,
			status TEXT NOT NULL,
			metrics_json TEXT NOT NULL,
			cases_json TEXT NOT NULL,
			created_at TEXT NOT NULL,
			completed_at TEXT,
			created_by TEXT NOT NULL,
			updated_by TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS ix_eval_runs_dataset_id ON eval_runs(dataset_id)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func now() time.Time {
	return time.Now().UTC().Truncate(time.Millisecond)
}

func parseTime(value string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, value)
	return t
}

func normalizeErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

var ErrNotFound = errors.New("not found")

func csv(values []string) string {
	return strings.Join(values, ",")
}

func splitCSV(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func scanDocument(scanner interface {
	Scan(dest ...any) error
}) (core.Document, error) {
	var d core.Document
	var createdAt, updatedAt, strategies string
	err := scanner.Scan(&d.ID, &d.FileName, &d.ContentType, &d.FileHash, &d.FilePath, &d.Status, &d.ErrorMessage, &d.ChunkCount, &createdAt, &updatedAt, &strategies)
	d.Strategies = []core.ChunkingStrategy{}
	for _, strategy := range splitCSV(strategies) {
		d.Strategies = append(d.Strategies, core.ChunkingStrategy(strategy))
	}
	d.CreatedAt = parseTime(createdAt)
	d.UpdatedAt = parseTime(updatedAt)
	return d, err
}

func scanChunk(scanner interface {
	Scan(dest ...any) error
}) (core.Chunk, error) {
	var c core.Chunk
	var createdAt string
	err := scanner.Scan(&c.ID, &c.DocumentID, &c.Strategy, &c.Ordinal, &c.Heading, &c.Text, &c.TokenCount, &createdAt)
	c.CreatedAt = parseTime(createdAt)
	return c, err
}

func wrap(name string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", name, err)
}
