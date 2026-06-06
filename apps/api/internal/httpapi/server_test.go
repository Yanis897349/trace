package httpapi

import (
	"bytes"
	"context"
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

	if matches, _ := filepath.Glob(filepath.Join(dir, "uploads", "*.md")); len(matches) != 1 {
		t.Fatalf("expected stored upload, got %v", matches)
	}
}

type multipartUpload struct {
	body        *bytes.Buffer
	contentType string
}

func multipartBody(t *testing.T, field, name string, content []byte) multipartUpload {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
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
