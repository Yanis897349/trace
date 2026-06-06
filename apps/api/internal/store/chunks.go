package store

import (
	"context"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

const timeFormat = "2006-01-02T15:04:05.999999999Z07:00"

func (s *Store) ReplaceChunks(ctx context.Context, documentID string, strategy core.ChunkingStrategy, chunks []core.Chunk) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM chunks WHERE document_id = ? AND strategy = ?`, documentID, strategy); err != nil {
		return 0, err
	}
	ts := now().Format(timeFormat)
	for _, chunk := range chunks {
		if chunk.ID == "" {
			chunk.ID = core.NewID()
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO chunks
			(id, document_id, strategy, ordinal, heading, text, token_count, created_at, created_by)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'local')`,
			chunk.ID, documentID, chunk.Strategy, chunk.Ordinal, chunk.Heading, chunk.Text, chunk.TokenCount, ts); err != nil {
			return 0, err
		}
	}
	var chunkCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM chunks WHERE document_id = ?`, documentID).Scan(&chunkCount); err != nil {
		return 0, err
	}
	return chunkCount, tx.Commit()
}

func (s *Store) CountChunksByStrategy(ctx context.Context, documentID string, strategy core.ChunkingStrategy) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM chunks WHERE document_id = ? AND strategy = ?`, documentID, strategy).Scan(&count)
	return count, err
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

func (s *Store) GetChunk(ctx context.Context, id string) (core.Chunk, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, document_id, strategy, ordinal, heading, text, token_count, created_at
		FROM chunks WHERE id = ?`, id)
	chunk, err := scanChunk(row)
	return chunk, normalizeErr(err)
}
