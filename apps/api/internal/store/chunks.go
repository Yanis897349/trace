package store

import (
	"context"
	"strings"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

const timeFormat = "2006-01-02T15:04:05.999999999Z07:00"

func (s *Store) CommitChunks(ctx context.Context, documentID string, chunks []core.Chunk) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	ts := now().Format(timeFormat)
	for _, chunk := range chunks {
		if _, err := tx.ExecContext(ctx, `INSERT INTO chunks
			(id, document_id, strategy, ordinal, heading, text, token_count, created_at, created_by)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'local')`,
			chunk.ID, documentID, chunk.Strategy, chunk.Ordinal, chunk.Heading, chunk.Text, chunk.TokenCount, ts); err != nil {
			return err
		}
	}
	var chunkCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM chunks WHERE document_id = ?`, documentID).Scan(&chunkCount); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE documents SET status=?,error_message='',chunk_count=?,updated_at=?,updated_by='local' WHERE id=?`, core.DocumentComplete, chunkCount, ts, documentID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) HasChunks(ctx context.Context, strategy core.ChunkingStrategy) (bool, error) {
	var found bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM chunks WHERE strategy=?)`, strategy).Scan(&found)
	return found, err
}

func (s *Store) ListChunks(ctx context.Context, documentID string) ([]core.Chunk, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, document_id, strategy, ordinal, heading, text, token_count, created_at
		FROM chunks WHERE document_id = ? ORDER BY strategy ASC, ordinal ASC`, documentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chunks := []core.Chunk{}
	for rows.Next() {
		chunk, err := scanChunk(rows)
		if err != nil {
			return nil, err
		}
		chunks = append(chunks, chunk)
	}
	return chunks, rows.Err()
}

// CitationSources accepts ranked point IDs only. Deleted and uncommitted chunks
// are never evidence, even if a stale vector remains in the collection.
func (s *Store) CitationSources(ctx context.Context, strategy core.ChunkingStrategy, ids []string) (map[string]core.Citation, error) {
	sources := make(map[string]core.Citation, len(ids))
	if len(ids) == 0 {
		return sources, nil
	}
	args := []any{strategy}
	for _, id := range ids {
		args = append(args, id)
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	rows, err := s.db.QueryContext(ctx, `SELECT c.id,c.document_id,d.file_name,c.heading,c.text
        FROM chunks c JOIN documents d ON c.document_id = d.id
        WHERE c.strategy = ? AND c.id IN (`+placeholders+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c core.Citation
		if err := rows.Scan(&c.ChunkID, &c.DocumentID, &c.FileName, &c.Heading, &c.Text); err != nil {
			return nil, err
		}
		sources[c.ChunkID] = c
	}
	return sources, rows.Err()
}
