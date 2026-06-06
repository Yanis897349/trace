package vector

import (
	"context"
	"math"
	"sort"
	"sync"
)

type Memory struct {
	mu     sync.RWMutex
	points []Point
}

func NewMemory() *Memory {
	return &Memory{}
}

func (m *Memory) Ensure(context.Context) error {
	return nil
}

func (m *Memory) Upsert(_ context.Context, points []Point) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, point := range points {
		replaced := false
		for i, existing := range m.points {
			if existing.ID == point.ID {
				m.points[i] = point
				replaced = true
				break
			}
		}
		if !replaced {
			m.points = append(m.points, point)
		}
	}
	return nil
}

func (m *Memory) Search(_ context.Context, query []float32, opts SearchOptions) ([]Result, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var results []Result
	for _, point := range m.points {
		if opts.Strategy != "" && point.Payload["strategy"] != opts.Strategy {
			continue
		}
		if opts.DocumentID != "" && point.Payload["document_id"] != opts.DocumentID {
			continue
		}
		results = append(results, Result{ID: point.ID, Score: cosine(query, point.Vector), Payload: point.Payload})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Score > results[j].Score })
	if opts.TopK > 0 && len(results) > opts.TopK {
		results = results[:opts.TopK]
	}
	return results, nil
}

func (m *Memory) DeleteDocument(ctx context.Context, documentID string) error {
	return m.DeleteDocumentStrategy(ctx, documentID, "")
}

func (m *Memory) DeleteDocumentStrategy(_ context.Context, documentID string, strategy string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	next := m.points[:0]
	for _, point := range m.points {
		if point.Payload["document_id"] != documentID || (strategy != "" && point.Payload["strategy"] != strategy) {
			next = append(next, point)
		}
	}
	m.points = next
	return nil
}

func cosine(a, b []float32) float64 {
	var dot, aa, bb float64
	for i := range a {
		if i >= len(b) {
			break
		}
		av := float64(a[i])
		bv := float64(b[i])
		dot += av * bv
		aa += av * av
		bb += bv * bv
	}
	if aa == 0 || bb == 0 {
		return 0
	}
	return dot / (math.Sqrt(aa) * math.Sqrt(bb))
}
