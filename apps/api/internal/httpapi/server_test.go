package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Yanis897349/trace/apps/api/internal/config"
	"github.com/Yanis897349/trace/apps/api/internal/provider"
	"github.com/Yanis897349/trace/apps/api/internal/store"
	"github.com/Yanis897349/trace/apps/api/internal/vector"
)

func TestUploadListAndAsk(t *testing.T) {
	ctx := context.Background()
	repo, err := store.Open(ctx, "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()

	dir := t.TempDir()
	api := New(Dependencies{
		Config: config.Config{DataDir: dir, ChatModel: "fake", EvalModel: "fake"},
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Store:  repo,
		Models: provider.Fake{Dimension: 32},
		Vector: vector.NewMemory(),
	})

	upload := multipartBody(t, "file", "trace.md", []byte("# Trace\nTrace is a local-first RAG knowledge base."))
	req := httptest.NewRequest(http.MethodPost, "/api/documents", upload.body)
	req.Header.Set("Content-Type", upload.contentType)
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("upload status %d body %s", res.Code, res.Body.String())
	}

	res = httptest.NewRecorder()
	api.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/documents", nil))
	if res.Code != http.StatusOK || !bytes.Contains(res.Body.Bytes(), []byte("trace.md")) {
		t.Fatalf("list response %d %s", res.Code, res.Body.String())
	}

	res = httptest.NewRecorder()
	api.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/questions", bytes.NewBufferString(`{"question":"What is Trace?","topK":3}`)))
	if res.Code != http.StatusOK || !bytes.Contains(res.Body.Bytes(), []byte("citations")) {
		t.Fatalf("ask response %d %s", res.Code, res.Body.String())
	}

	upload = multipartBodyWithFields(t, "file", "trace.md", []byte("# Trace\nTrace is a local-first RAG knowledge base."), map[string]string{
		"strategy": "fixed",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/documents", upload.body)
	req.Header.Set("Content-Type", upload.contentType)
	res = httptest.NewRecorder()
	api.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("fixed upload status %d body %s", res.Code, res.Body.String())
	}

	res = httptest.NewRecorder()
	api.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/questions", bytes.NewBufferString(`{"question":"What is Trace?","topK":3,"strategy":"fixed"}`)))
	if res.Code != http.StatusOK || !bytes.Contains(res.Body.Bytes(), []byte("trace.md")) {
		t.Fatalf("fixed ask response %d %s", res.Code, res.Body.String())
	}

	if matches, _ := filepath.Glob(filepath.Join(dir, "uploads", "*.md")); len(matches) != 1 {
		t.Fatalf("expected stored upload, got %v", matches)
	}
}

func TestDeleteDocumentKeepsMetadataWhenVectorDeleteFails(t *testing.T) {
	ctx := context.Background()
	repo, err := store.Open(ctx, "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()

	dir := t.TempDir()
	api := New(Dependencies{
		Config: config.Config{DataDir: dir, ChatModel: "fake", EvalModel: "fake"},
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Store:  repo,
		Models: provider.Fake{Dimension: 32},
		Vector: failingDeleteVector{Store: vector.NewMemory()},
	})

	upload := multipartBody(t, "file", "trace.md", []byte("# Trace\nTrace is a local-first RAG knowledge base."))
	req := httptest.NewRequest(http.MethodPost, "/api/documents", upload.body)
	req.Header.Set("Content-Type", upload.contentType)
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("upload status %d body %s", res.Code, res.Body.String())
	}

	var doc struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(res.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}

	res = httptest.NewRecorder()
	api.ServeHTTP(res, httptest.NewRequest(http.MethodDelete, "/api/documents/"+doc.ID, nil))
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("delete status %d body %s", res.Code, res.Body.String())
	}

	res = httptest.NewRecorder()
	api.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/documents/"+doc.ID, nil))
	if res.Code != http.StatusOK {
		t.Fatalf("document should remain after failed vector delete, got %d %s", res.Code, res.Body.String())
	}
}

type multipartUpload struct {
	body        *bytes.Buffer
	contentType string
}

func multipartBody(t *testing.T, field, name string, content []byte) multipartUpload {
	return multipartBodyWithFields(t, field, name, content, nil)
}

func multipartBodyWithFields(t *testing.T, field, name string, content []byte, fields map[string]string) multipartUpload {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	part, err := writer.CreateFormFile(field, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return multipartUpload{body: body, contentType: writer.FormDataContentType()}
}

type failingDeleteVector struct {
	vector.Store
}

func (f failingDeleteVector) DeleteDocument(context.Context, string) error {
	return errors.New("vector delete failed")
}

func (f failingDeleteVector) DeleteDocumentStrategy(ctx context.Context, documentID string, strategy string) error {
	return f.Store.DeleteDocumentStrategy(ctx, documentID, strategy)
}
