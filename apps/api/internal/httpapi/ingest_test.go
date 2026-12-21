package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/Yanis897349/trace/apps/api/internal/core"
	"github.com/Yanis897349/trace/apps/api/internal/provider"
	"github.com/Yanis897349/trace/apps/api/internal/vector"
)

func TestEmptyListsAreArrays(t *testing.T) {
	api, _ := testServer(t, provider.Fake{}, vector.NewMemory())
	for path, key := range map[string]string{"/api/documents": "documents", "/api/evals/runs": "runs"} {
		res := httptest.NewRecorder()
		api.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		if res.Code != http.StatusOK || strings.TrimSpace(res.Body.String()) != `{"`+key+`":[]}` {
			t.Errorf("%s returned %d %s", path, res.Code, res.Body.String())
		}
	}
}

func postDocument(t *testing.T, api http.Handler, ctx context.Context, content, strategy string) *httptest.ResponseRecorder {
	t.Helper()
	upload := multipartBodyWithFields(t, "file", "private.txt", []byte(content), map[string]string{"strategy": strategy})
	req := httptest.NewRequest(http.MethodPost, "/api/documents", upload.body).WithContext(ctx)
	req.Header.Set("Content-Type", upload.contentType)
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)
	return res
}

func TestConcurrentUploadsShareOneFileAndKeepEvidenceInSQLite(t *testing.T) {
	ctx := context.Background()
	v := vector.NewMemory()
	api, dir := testServer(t, provider.Fake{}, v)
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if res := postDocument(t, api, ctx, "local evidence", "fixed"); res.Code != http.StatusCreated {
				t.Errorf("upload %d %s", res.Code, res.Body.String())
			}
		}()
	}
	wg.Wait()
	entries, err := os.ReadDir(filepath.Join(dir, "uploads"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("uploads %+v, %v", entries, err)
	}
	results, err := v.Search(ctx, []float32{1}, vector.SearchOptions{TopK: 10})
	if err != nil || len(results) != 1 || len(results[0].Payload) != 2 || results[0].Payload["strategy"] != "fixed" || results[0].Payload["document_id"] == "" {
		t.Fatalf("expected one point with only filter metadata, got %+v %v", results, err)
	}

	// An older collection may contain uncommitted points or outdated text.
	if err := v.Upsert(ctx, []vector.Point{
		{ID: "orphan", Vector: []float32{1}, Payload: map[string]any{"strategy": "fixed", "text": "old text"}},
		{ID: results[0].ID, Vector: []float32{1}, Payload: map[string]any{"strategy": "fixed", "text": "stale text"}},
	}); err != nil {
		t.Fatal(err)
	}
	res := httptest.NewRecorder()
	api.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/questions", bytes.NewBufferString(`{"question":"What?","strategy":"fixed"}`)))
	var answer core.QuestionRun
	if err := json.Unmarshal(res.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	if res.Code != http.StatusOK || len(answer.Citations) != 1 || answer.Citations[0].Text != "local evidence" {
		t.Fatalf("unexpected evidence %d %s", res.Code, res.Body.String())
	}
}

type interruptedModel struct {
	provider.Fake
	calls  []int
	cancel context.CancelFunc
}

func (m *interruptedModel) Embeddings(ctx context.Context, input []string) ([][]float32, error) {
	m.calls = append(m.calls, len(input))
	if m.cancel != nil && len(m.calls) == 2 {
		m.cancel()
		return nil, context.Canceled
	}
	return m.Fake.Embeddings(ctx, input)
}

func TestInterruptedBatchLeavesPriorStrategyUsableAndCanRetry(t *testing.T) {
	v := vector.NewMemory()
	m := &interruptedModel{}
	api, _ := testServer(t, m, v)
	ctx := context.Background()
	text := strings.Repeat("evidence ", 6000)
	if res := postDocument(t, api, ctx, text, "fixed"); res.Code != http.StatusCreated {
		t.Fatalf("first upload: %d %s", res.Code, res.Body.String())
	}
	interrupted, cancel := context.WithCancel(ctx)
	defer cancel()
	m.calls = nil
	m.cancel = cancel
	if res := postDocument(t, api, interrupted, text, "sentence"); res.Code < 400 || !errors.Is(interrupted.Err(), context.Canceled) {
		t.Fatalf("expected cancellation, got %d %s", res.Code, res.Body.String())
	}
	if !reflect.DeepEqual(m.calls, []int{32, 2}) {
		t.Fatalf("embedding batches: %v", m.calls)
	}
	res := httptest.NewRecorder()
	api.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/documents", nil))
	var list struct{ Documents []core.Document }
	if err := json.Unmarshal(res.Body.Bytes(), &list); err != nil || len(list.Documents) != 1 {
		t.Fatalf("document listing %s %v", res.Body.String(), err)
	}
	doc := list.Documents[0]
	if doc.Status != core.DocumentComplete || doc.ChunkCount != 34 || !reflect.DeepEqual(doc.Strategies, []core.ChunkingStrategy{core.ChunkingFixed}) {
		t.Fatalf("prior strategy lost: %+v", doc)
	}
	if results, err := v.Search(ctx, []float32{1}, vector.SearchOptions{Strategy: "sentence"}); err != nil || len(results) > 0 {
		t.Fatalf("found %d partial points: %v", len(results), err)
	}
	m.cancel = nil
	if retry := postDocument(t, api, ctx, text, "sentence"); retry.Code != http.StatusCreated || !strings.Contains(retry.Body.String(), `"chunkCount":68`) {
		t.Fatalf("retry failed: %d %s", retry.Code, retry.Body.String())
	}
}

func TestEmptyCorpusNeverCallsProvider(t *testing.T) {
	api, _ := testServer(t, nil, nil)
	res := httptest.NewRecorder()
	api.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/questions", strings.NewReader(`{"question":"Private question"}`)))
	var run core.QuestionRun
	if err := json.Unmarshal(res.Body.Bytes(), &run); err != nil || res.Code != http.StatusOK || run.Answer != "not enough information" || run.Citations == nil || len(run.Citations) != 0 {
		t.Errorf("empty query returned %d %s", res.Code, res.Body.String())
	}
}
