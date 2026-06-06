package store

import (
	"context"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

const timeFormat = "2006-01-02T15:04:05.999999999Z07:00"

func (s *Store) ReplaceChunks(ctx context.Context, documentID string, chunks []core.Chunk) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM chunks WHERE document_id = ?`, documentID); err != nil {
		return err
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
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListChunks(ctx context.Context, documentID string) ([]core.Chunk, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, document_id, strategy, ordinal, heading, text, token_count, created_at
		FROM chunks WHERE document_id = ? ORDER BY ordinal ASC`, documentID)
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
