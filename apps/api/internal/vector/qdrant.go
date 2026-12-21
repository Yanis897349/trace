package vector

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type QdrantConfig struct {
	URL        string
	Collection string
	Dimension  int
	HTTPClient *http.Client
}

type Qdrant struct {
	cfg QdrantConfig
}

func NewQdrant(cfg QdrantConfig) *Qdrant {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	cfg.URL = strings.TrimRight(cfg.URL, "/")
	return &Qdrant{cfg: cfg}
}

func (q *Qdrant) path() string {
	return "/collections/" + url.PathEscape(q.cfg.Collection)
}

type statusError int

func (e statusError) Error() string {
	return fmt.Sprintf("%d %s", e, http.StatusText(int(e)))
}

type vectorConfig struct {
	Size     int    `json:"size"`
	Distance string `json:"distance"`
}

func (q *Qdrant) checkCollection(ctx context.Context) error {
	var response struct {
		Result struct {
			Config struct {
				Params struct {
					Vectors vectorConfig
				}
			}
		}
	}
	if err := q.do(ctx, http.MethodGet, q.path(), nil, &response); err != nil {
		return err
	}
	got := response.Result.Config.Params.Vectors
	if got.Size != q.cfg.Dimension || got.Distance != "Cosine" {
		return fmt.Errorf("qdrant collection %q requires a single %d-dimensional Cosine vector, found size %d and distance %q", q.cfg.Collection, q.cfg.Dimension, got.Size, got.Distance)
	}
	return nil
}

func (q *Qdrant) Ensure(ctx context.Context) error {
	err := q.checkCollection(ctx)
	if !errors.Is(err, statusError(http.StatusNotFound)) {
		return err
	}
	body := map[string]any{"vectors": vectorConfig{Size: q.cfg.Dimension, Distance: "Cosine"}}
	if err = q.do(ctx, http.MethodPut, q.path(), body, nil); errors.Is(err, statusError(http.StatusConflict)) {
		// Another writer may have created a collection with a different schema.
		return q.checkCollection(ctx)
	}
	return err
}

func (q *Qdrant) Upsert(ctx context.Context, points []Point) error {
	body := map[string]any{"points": points}
	return q.do(ctx, http.MethodPut, q.path()+"/points?wait=true", body, nil)
}

func (q *Qdrant) Search(ctx context.Context, query []float32, opts SearchOptions) ([]Result, error) {
	must := []map[string]any{}
	if opts.Strategy != "" {
		must = append(must, match("strategy", opts.Strategy))
	}
	if opts.DocumentID != "" {
		must = append(must, match("document_id", opts.DocumentID))
	}
	body := map[string]any{
		"query":        query,
		"limit":        opts.TopK,
		"with_payload": []string{"document_id", "strategy"},
	}
	if len(must) > 0 {
		body["filter"] = map[string]any{"must": must}
	}
	var response struct {
		Result struct{ Points []Result }
	}
	if err := q.do(ctx, http.MethodPost, q.path()+"/points/query", body, &response); err != nil {
		return nil, err
	}
	if response.Result.Points == nil {
		return nil, fmt.Errorf("qdrant query returned no points array")
	}
	return response.Result.Points, nil
}

func (q *Qdrant) DeleteDocument(ctx context.Context, documentID string) error {
	return q.DeleteDocumentStrategy(ctx, documentID, "")
}

func (q *Qdrant) DeleteDocumentStrategy(ctx context.Context, documentID string, strategy string) error {
	must := []map[string]any{match("document_id", documentID)}
	if strategy != "" {
		must = append(must, match("strategy", strategy))
	}
	body := map[string]any{"filter": map[string]any{"must": must}}
	err := q.do(ctx, http.MethodPost, q.path()+"/points/delete?wait=true", body, nil)
	if errors.Is(err, statusError(http.StatusNotFound)) {
		// A failed first upload may never have created the collection.
		var exists struct{ Result struct{ Exists *bool } }
		if q.do(ctx, http.MethodGet, q.path()+"/exists", nil, &exists) == nil && exists.Result.Exists != nil && !*exists.Result.Exists {
			return nil
		}
	}
	return err
}

func match(key, value string) map[string]any {
	return map[string]any{"key": key, "match": map[string]any{"value": value}}
}

func (q *Qdrant) do(ctx context.Context, method, path string, body any, out any) error {
	var payload []byte
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = data
	}
	req, err := http.NewRequestWithContext(ctx, method, q.cfg.URL+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := q.cfg.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("qdrant %s %s: %w", method, path, statusError(res.StatusCode))
	}
	limited := io.LimitReader(res.Body, 4<<20)
	if out == nil {
		_, err := io.Copy(io.Discard, limited)
		return err
	}
	return json.NewDecoder(limited).Decode(out)
}
