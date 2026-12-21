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
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Yanis897349/trace/apps/api/internal/config"
	"github.com/Yanis897349/trace/apps/api/internal/core"
	"github.com/Yanis897349/trace/apps/api/internal/provider"
	"github.com/Yanis897349/trace/apps/api/internal/store"
	"github.com/Yanis897349/trace/apps/api/internal/vector"
)

func TestUploadListAndAsk(t *testing.T) {
	testDocumentLifecycle(t, vector.NewMemory())
}

func TestQdrantLifecycle(t *testing.T) {
	base := strings.TrimRight(os.Getenv("TRACE_TEST_QDRANT_URL"), "/")
	if base == "" {
		t.Skip("set TRACE_TEST_QDRANT_URL to run with Qdrant")
	}
	name := "trace_test_" + core.NewID()
	q := vector.NewQdrant(vector.QdrantConfig{URL: base, Collection: name, Dimension: 32})
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodDelete, base+"/collections/"+name, nil)
		if err != nil {
			t.Error(err)
			return
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Error(err)
			return
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Errorf("remove test collection %s: %s", name, res.Status)
		}
	})
	if err := q.DeleteDocument(context.Background(), "never-indexed"); err != nil {
		t.Fatal(err)
	}
	testDocumentLifecycle(t, q)
	incompatible := vector.NewQdrant(vector.QdrantConfig{URL: base, Collection: name, Dimension: 12})
	if err := incompatible.Ensure(context.Background()); err == nil {
		t.Error("accepted incompatible embedding size")
	}
}

func testDocumentLifecycle(t *testing.T, vectors vector.Store) {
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
		Vector: vectors,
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

	var answer core.QuestionRun
	if err := json.Unmarshal(res.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	if len(answer.Citations) != 1 || answer.Citations[0].FileName != "trace.md" || !strings.Contains(answer.Citations[0].Text, "local-first") {
		t.Fatalf("expected a single fixed citation, got %+v", answer.Citations)
	}
	id := answer.Citations[0].DocumentID
	if matches, _ := filepath.Glob(filepath.Join(dir, "uploads", "*.md")); len(matches) != 1 {
		t.Fatalf("expected stored upload, got %v", matches)
	}
	upload = multipartBody(t, "file", "other.txt", []byte("Different content"))
	req = httptest.NewRequest(http.MethodPost, "/api/documents", upload.body)
	req.Header.Set("Content-Type", upload.contentType)
	res = httptest.NewRecorder()
	api.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("second document: %d %s", res.Code, res.Body.String())
	}

	res = httptest.NewRecorder()
	api.ServeHTTP(res, httptest.NewRequest(http.MethodDelete, "/api/documents/"+id, nil))
	if res.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", res.Code, res.Body.String())
	}
	if matches, _ := filepath.Glob(filepath.Join(dir, "uploads", "*.md")); len(matches) != 0 {
		t.Errorf("deleted file remains %v", matches)
	}
	query, err := (provider.Fake{Dimension: 32}).Embeddings(ctx, []string{"Trace"})
	if err != nil {
		t.Fatal(err)
	}
	results, err := vectors.Search(ctx, query[0], vector.SearchOptions{TopK: 10})
	if err != nil || len(results) != 1 || results[0].Payload["document_id"] == id {
		t.Fatalf("expected only second document after deletion, got %+v %v", results, err)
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
