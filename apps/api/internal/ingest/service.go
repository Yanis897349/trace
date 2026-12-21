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
	"slices"
	"strings"
	"sync"
	"time"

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

	// One writer owns the file, SQLite rows and vectors in this local process.
	// Reads can still use previously committed chunks during indexing.
	writer sync.Mutex
}

type UploadRequest struct {
	File     multipart.File
	Header   *multipart.FileHeader
	Strategy core.ChunkingStrategy
}

func (s *Service) Upload(ctx context.Context, req UploadRequest) (core.Document, error) {
	if req.File == nil || req.Header == nil {
		return core.Document{}, core.InvalidInput("file is required")
	}
	ext := strings.ToLower(filepath.Ext(req.Header.Filename))
	if ext != ".pdf" && ext != ".md" && ext != ".markdown" && ext != ".txt" {
		return core.Document{}, core.InvalidInput(fmt.Sprintf("unsupported file type %s", ext))
	}
	strategy, err := req.Strategy.Normalize()
	if err != nil {
		return core.Document{}, err
	}
	if err := os.MkdirAll(filepath.Join(s.DataDir, "uploads"), 0o700); err != nil {
		return core.Document{}, err
	}

	id := core.NewID()
	path := filepath.Join(s.DataDir, "uploads", id+ext)
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return core.Document{}, err
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.Remove(path)
		}
	}()

	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(out, hash), req.File)
	if err := errors.Join(copyErr, out.Close()); err != nil {
		return core.Document{}, err
	}
	fileHash := hex.EncodeToString(hash.Sum(nil))

	s.writer.Lock()
	defer s.writer.Unlock()
	doc, err := s.Store.FindDocumentByHash(ctx, fileHash)
	switch {
	case errors.Is(err, store.ErrNotFound):
		doc, err = s.Store.CreateDocument(ctx, core.Document{
			ID:          id,
			FileName:    filepath.Base(req.Header.Filename),
			ContentType: req.Header.Header.Get("Content-Type"),
			FileHash:    fileHash,
			FilePath:    path,
		})
		if err != nil {
			return core.Document{}, err
		}
		keep = true
	case err != nil:
		return core.Document{}, err
	case slices.Contains(doc.Strategies, strategy):
		return doc, nil
	}
	return s.process(ctx, doc, strategy)
}

func (s *Service) process(ctx context.Context, doc core.Document, strategy core.ChunkingStrategy) (_ core.Document, err error) {
	wroteVectors, committed := false, false
	defer func() {
		if err == nil || committed {
			return
		}
		// A disconnected client must not leave the document in processing.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		status := core.DocumentFailed
		if doc.ChunkCount > 0 {
			status = core.DocumentComplete
		}
		message := "Indexing failed. Check the Trace API log and retry the upload."
		if errors.Is(err, core.ErrInvalidInput) {
			message = err.Error()
		}
		err = errors.Join(err, s.Store.UpdateDocumentStatus(cleanup, doc.ID, status, message, doc.ChunkCount))
		if wroteVectors {
			err = errors.Join(err, s.Vector.DeleteDocumentStrategy(cleanup, doc.ID, string(strategy)))
		}
	}()

	if err = s.Store.UpdateDocumentStatus(ctx, doc.ID, core.DocumentProcessing, "", doc.ChunkCount); err != nil {
		return core.Document{}, err
	}
	text, err := ExtractText(ctx, doc.FilePath)
	if err != nil {
		return core.Document{}, err
	}
	chunks := Chunk(doc.ID, text, ChunkOptions{Strategy: strategy, Size: 220, Overlap: 40})
	if len(chunks) == 0 {
		return core.Document{}, core.InvalidInput("no text to index")
	}

	if err = s.Vector.Ensure(ctx); err != nil {
		return core.Document{}, err
	}
	// Clear orphaned batches from a previous incomplete attempt. Upload never
	// calls process for a strategy already present in SQLite.
	if err = s.Vector.DeleteDocumentStrategy(ctx, doc.ID, string(strategy)); err != nil {
		return core.Document{}, err
	}
	const batchSize = 32
	for start := 0; start < len(chunks); start += batchSize {
		batch := chunks[start:min(start+batchSize, len(chunks))]
		points, embedErr := s.embed(ctx, batch)
		if embedErr != nil {
			return core.Document{}, embedErr
		}
		wroteVectors = true
		if err = s.Vector.Upsert(ctx, points); err != nil {
			return core.Document{}, err
		}
	}
	if err = s.Store.CommitChunks(ctx, doc.ID, chunks); err != nil {
		return core.Document{}, err
	}
	committed = true
	return s.Store.GetDocument(ctx, doc.ID)
}

func (s *Service) embed(ctx context.Context, chunks []core.Chunk) ([]vector.Point, error) {
	inputs := make([]string, len(chunks))
	for i, c := range chunks {
		inputs[i] = c.Text
	}
	embeddings, err := s.Models.Embeddings(ctx, inputs)
	if err != nil {
		return nil, err
	}
	if len(embeddings) != len(inputs) {
		return nil, fmt.Errorf("expected %d embeddings, received %d", len(inputs), len(embeddings))
	}
	points := make([]vector.Point, len(chunks))
	for i, chunk := range chunks {
		points[i] = vector.Point{
			ID: chunk.ID, Vector: embeddings[i],
			Payload: map[string]any{"document_id": chunk.DocumentID, "strategy": string(chunk.Strategy)},
		}
	}
	return points, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	s.writer.Lock()
	defer s.writer.Unlock()
	doc, err := s.Store.GetDocument(ctx, id)
	if err != nil {
		return err
	}
	if err = s.Vector.DeleteDocument(ctx, id); err != nil {
		return err
	}
	if err = os.Remove(doc.FilePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// After removing the source, complete the local delete even on disconnect.
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.Store.DeleteDocument(cleanup, id)
}
