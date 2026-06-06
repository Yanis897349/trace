package rag

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Yanis897349/trace/apps/api/internal/core"
	"github.com/Yanis897349/trace/apps/api/internal/provider"
	"github.com/Yanis897349/trace/apps/api/internal/store"
	"github.com/Yanis897349/trace/apps/api/internal/vector"
)

type Service struct {
	Store  *store.Store
	Models provider.Client
	Vector vector.Store
	Model  string
}

type AskRequest struct {
	Question string                `json:"question"`
	TopK     int                   `json:"topK"`
	Strategy core.ChunkingStrategy `json:"strategy"`
}

func (s Service) Ask(ctx context.Context, req AskRequest) (core.QuestionRun, error) {
	start := time.Now()
	if strings.TrimSpace(req.Question) == "" {
		return core.QuestionRun{}, core.InvalidInput("question is required")
	}
	if req.TopK <= 0 {
		req.TopK = 5
	}
	if req.Strategy == "" {
		req.Strategy = core.ChunkingMarkdown
	}

	embeddingStart := time.Now()
	embeddings, err := s.Models.Embeddings(ctx, []string{req.Question})
	if err != nil {
		return core.QuestionRun{}, err
	}
	embeddingMs := elapsed(embeddingStart)

	retrievalStart := time.Now()
	results, err := s.Vector.Search(ctx, embeddings[0], vector.SearchOptions{TopK: req.TopK, Strategy: string(req.Strategy)})
	if err != nil {
		return core.QuestionRun{}, err
	}
	citations := citationsFromResults(results)
	retrievalMs := elapsed(retrievalStart)

	answer := "not enough information"
	generationMs := int64(0)
	if len(citations) > 0 {
		generationStart := time.Now()
		answer, err = s.Models.Chat(ctx, []provider.Message{
			{Role: "system", Content: "Answer only from the provided evidence. If the evidence is insufficient, say \"not enough information\". Include bracketed chunk ids for supported claims."},
			{Role: "user", Content: buildPrompt(req.Question, citations)},
		}, s.Model)
		if err != nil {
			return core.QuestionRun{}, err
		}
		generationMs = elapsed(generationStart)
	}

	run := core.QuestionRun{
		ID:        core.NewID(),
		Question:  req.Question,
		Answer:    answer,
		Citations: citations,
		Latency: core.LatencyBreakdown{
			EmbeddingMs:  embeddingMs,
			RetrievalMs:  retrievalMs,
			GenerationMs: generationMs,
			TotalMs:      elapsed(start),
		},
		CreatedAt: time.Now().UTC(),
	}
	return s.Store.SaveQuestionRun(ctx, run)
}

func citationsFromResults(results []vector.Result) []core.Citation {
	citations := make([]core.Citation, 0, len(results))
	for _, result := range results {
		payload := result.Payload
		citations = append(citations, core.Citation{
			ChunkID:    stringValue(payload["chunk_id"]),
			DocumentID: stringValue(payload["document_id"]),
			FileName:   stringValue(payload["file_name"]),
			Heading:    stringValue(payload["heading"]),
			Text:       stringValue(payload["text"]),
			Score:      result.Score,
		})
	}
	return citations
}

func buildPrompt(question string, citations []core.Citation) string {
	var b strings.Builder
	b.WriteString("Question:\n")
	b.WriteString(question)
	b.WriteString("\n\nEvidence:\n")
	for _, citation := range citations {
		fmt.Fprintf(&b, "[%s] %s\n%s\n\n", citation.ChunkID, citation.FileName, citation.Text)
	}
	return b.String()
}

func stringValue(value any) string {
	switch v := value.(type) {
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}

func elapsed(start time.Time) int64 {
	return time.Since(start).Milliseconds()
}
