package vector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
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
		cfg.HTTPClient = http.DefaultClient
	}
	cfg.URL = strings.TrimRight(cfg.URL, "/")
	return &Qdrant{cfg: cfg}
}

func (q *Qdrant) Ensure(ctx context.Context) error {
	body := map[string]any{
		"vectors": map[string]any{
			"size":     q.cfg.Dimension,
			"distance": "Cosine",
		},
	}
	return q.do(ctx, http.MethodPut, "/collections/"+q.cfg.Collection, body, nil)
}

func (q *Qdrant) Upsert(ctx context.Context, points []Point) error {
	body := map[string]any{"points": points}
	return q.do(ctx, http.MethodPut, "/collections/"+q.cfg.Collection+"/points?wait=true", body, nil)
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
		"vector":       query,
		"limit":        opts.TopK,
		"with_payload": true,
	}
	if len(must) > 0 {
		body["filter"] = map[string]any{"must": must}
	}
	var response struct {
		Result []Result `json:"result"`
	}
	if err := q.do(ctx, http.MethodPost, "/collections/"+q.cfg.Collection+"/points/search", body, &response); err != nil {
		return nil, err
	}
	return response.Result, nil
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
	return q.do(ctx, http.MethodPost, "/collections/"+q.cfg.Collection+"/points/delete?wait=true", body, nil)
}

func match(key, value string) map[string]any {
	return map[string]any{"key": key, "match": map[string]any{"value": value}}
}

func (q *Qdrant) do(ctx context.Context, method, path string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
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
		return fmt.Errorf("qdrant returned %s for %s", res.Status, path)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}
