package vector

import "context"

type Point struct {
	ID      string         `json:"id"`
	Vector  []float32      `json:"vector"`
	Payload map[string]any `json:"payload"`
}

type Result struct {
	ID      string         `json:"id"`
	Score   float64        `json:"score"`
	Payload map[string]any `json:"payload"`
}

type SearchOptions struct {
	TopK       int
	Strategy   string
	DocumentID string
}

type Store interface {
	Ensure(ctx context.Context) error
	Upsert(ctx context.Context, points []Point) error
	Search(ctx context.Context, query []float32, opts SearchOptions) ([]Result, error)
	DeleteDocument(ctx context.Context, documentID string) error
	DeleteDocumentStrategy(ctx context.Context, documentID string, strategy string) error
}
