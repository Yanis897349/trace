package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/Yanis897349/trace/apps/api/internal/core"
	"github.com/Yanis897349/trace/apps/api/internal/provider"
	"github.com/Yanis897349/trace/apps/api/internal/store"
	"github.com/Yanis897349/trace/apps/api/internal/vector"
)

type Service struct {
	DataDir string
	Store   *store.Store
	Models  provider.Client
	Vector  vector.Store
}

type UploadRequest struct {
	File     multipart.File
	Header   *multipart.FileHeader
	Strategy core.ChunkingStrategy
}

func (s Service) Upload(ctx context.Context, req UploadRequest) (core.Document, error) {
	if req.File == nil || req.Header == nil {
		return core.Document{}, core.InvalidInput("file is required")
	}
	ext := strings.ToLower(filepath.Ext(req.Header.Filename))
	if ext != ".pdf" && ext != ".md" && ext != ".markdown" && ext != ".txt" {
		return core.Document{}, core.InvalidInput(fmt.Sprintf("unsupported file type %s", ext))
	}
	if req.Strategy == "" {
		req.Strategy = core.ChunkingMarkdown
	}
	if err := os.MkdirAll(filepath.Join(s.DataDir, "uploads"), 0o755); err != nil {
		return core.Document{}, err
	}

	id := core.NewID()
	path := filepath.Join(s.DataDir, "uploads", id+ext)
	out, err := os.Create(path)
	if err != nil {
		return core.Document{}, err
	}
	defer out.Close()

	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(out, hash), req.File); err != nil {
		return core.Document{}, err
	}
	fileHash := hex.EncodeToString(hash.Sum(nil))

	existing, err := s.Store.FindDocumentByHash(ctx, fileHash)
	if err == nil {
		_ = os.Remove(path)
		count, err := s.Store.CountChunksByStrategy(ctx, existing.ID, req.Strategy)
		if err != nil {
			return core.Document{}, err
		}
		if existing.Status != core.DocumentComplete || count == 0 {
			return s.Process(ctx, existing.ID, req.Strategy)
		}
		return existing, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return core.Document{}, err
	}

	doc, err := s.Store.CreateDocument(ctx, core.Document{
		ID:          id,
		FileName:    filepath.Base(req.Header.Filename),
		ContentType: req.Header.Header.Get("Content-Type"),
		FileHash:    fileHash,
		FilePath:    path,
	})
	if err != nil {
		return core.Document{}, err
	}
	return s.Process(ctx, doc.ID, req.Strategy)
}

func (s Service) Process(ctx context.Context, documentID string, strategy core.ChunkingStrategy) (core.Document, error) {
	doc, err := s.Store.GetDocument(ctx, documentID)
	if err != nil {
		return core.Document{}, err
	}
	_ = s.Store.UpdateDocumentStatus(ctx, doc.ID, core.DocumentProcessing, "", 0)

	text, err := ExtractText(ctx, doc.FilePath)
	if err != nil {
		_ = s.Store.UpdateDocumentStatus(ctx, doc.ID, core.DocumentFailed, err.Error(), 0)
		return core.Document{}, err
	}
	chunks := Chunk(doc.ID, text, ChunkOptions{Strategy: strategy, Size: 220, Overlap: 40})
	if len(chunks) == 0 {
		err := core.InvalidInput("no chunks produced")
		_ = s.Store.UpdateDocumentStatus(ctx, doc.ID, core.DocumentFailed, err.Error(), 0)
		return core.Document{}, err
	}
	inputs := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		inputs = append(inputs, chunk.Text)
	}
	embeddings, err := s.Models.Embeddings(ctx, inputs)
	if err != nil {
		_ = s.Store.UpdateDocumentStatus(ctx, doc.ID, core.DocumentFailed, err.Error(), 0)
		return core.Document{}, err
	}
	if err := s.Vector.Ensure(ctx); err != nil {
		_ = s.Store.UpdateDocumentStatus(ctx, doc.ID, core.DocumentFailed, err.Error(), 0)
		return core.Document{}, err
	}
	points := make([]vector.Point, 0, len(chunks))
	for i, chunk := range chunks {
		points = append(points, vector.Point{
			ID:     chunk.ID,
			Vector: embeddings[i],
			Payload: map[string]any{
				"chunk_id":    chunk.ID,
				"document_id": doc.ID,
				"file_name":   doc.FileName,
				"strategy":    string(chunk.Strategy),
				"heading":     chunk.Heading,
				"text":        chunk.Text,
			},
		})
	}
	if err := s.Vector.DeleteDocumentStrategy(ctx, doc.ID, string(strategy)); err != nil {
		_ = s.Store.UpdateDocumentStatus(ctx, doc.ID, core.DocumentFailed, err.Error(), 0)
		return core.Document{}, err
	}
	if err := s.Vector.Upsert(ctx, points); err != nil {
		_ = s.Store.UpdateDocumentStatus(ctx, doc.ID, core.DocumentFailed, err.Error(), len(chunks))
		return core.Document{}, err
	}
	totalChunks, err := s.Store.ReplaceChunks(ctx, doc.ID, strategy, chunks)
	if err != nil {
		_ = s.Vector.DeleteDocumentStrategy(ctx, doc.ID, string(strategy))
		_ = s.Store.UpdateDocumentStatus(ctx, doc.ID, core.DocumentFailed, err.Error(), 0)
		return core.Document{}, err
	}
	if err := s.Store.UpdateDocumentStatus(ctx, doc.ID, core.DocumentComplete, "", totalChunks); err != nil {
		return core.Document{}, err
	}
	return s.Store.GetDocument(ctx, doc.ID)
}
