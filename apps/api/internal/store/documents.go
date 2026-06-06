package store

import (
	"context"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

func (s *Store) CreateDocument(ctx context.Context, d core.Document) (core.Document, error) {
	ts := now()
	if d.ID == "" {
		d.ID = core.NewID()
	}
	d.Status = core.DocumentQueued
	d.CreatedAt = ts
	d.UpdatedAt = ts
	_, err := s.db.ExecContext(ctx, `INSERT INTO documents
		(id, file_name, content_type, file_hash, file_path, status, chunk_count, created_at, updated_at, created_by, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'local', 'local')`,
		d.ID, d.FileName, d.ContentType, d.FileHash, d.FilePath, d.Status, d.ChunkCount, ts.Format(timeFormat), ts.Format(timeFormat))
	return d, wrap("create document", err)
}

func (s *Store) FindDocumentByHash(ctx context.Context, hash string) (core.Document, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, file_name, content_type, file_hash, file_path, status, error_message, chunk_count, created_at, updated_at
		FROM documents WHERE file_hash = ?`, hash)
	d, err := scanDocument(row)
	return d, normalizeErr(err)
}

func (s *Store) GetDocument(ctx context.Context, id string) (core.Document, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, file_name, content_type, file_hash, file_path, status, error_message, chunk_count, created_at, updated_at
		FROM documents WHERE id = ?`, id)
	d, err := scanDocument(row)
	return d, normalizeErr(err)
}

func (s *Store) ListDocuments(ctx context.Context) ([]core.Document, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, file_name, content_type, file_hash, file_path, status, error_message, chunk_count, created_at, updated_at
		FROM documents ORDER BY created_at DESC`)
	if err != nil {
		return nil, wrap("list documents", err)
	}
	defer rows.Close()

	var docs []core.Document
	for rows.Next() {
		d, err := scanDocument(rows)
		if err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}

func (s *Store) UpdateDocumentStatus(ctx context.Context, id string, status core.DocumentStatus, message string, chunkCount int) error {
	ts := now()
	_, err := s.db.ExecContext(ctx, `UPDATE documents
		SET status = ?, error_message = ?, chunk_count = ?, updated_at = ?, updated_by = 'local'
		WHERE id = ?`, status, message, chunkCount, ts.Format(timeFormat), id)
	return wrap("update document status", err)
}

func (s *Store) DeleteDocument(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM documents WHERE id = ?`, id)
	return wrap("delete document", err)
}
