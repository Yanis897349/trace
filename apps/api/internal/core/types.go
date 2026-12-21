package core

import (
	"errors"
	"fmt"
	"time"
)

var ErrInvalidInput = errors.New("invalid input")

func InvalidInput(message string) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, message)
}

type DocumentStatus string

const (
	DocumentQueued     DocumentStatus = "queued"
	DocumentProcessing DocumentStatus = "processing"
	DocumentComplete   DocumentStatus = "complete"
	DocumentFailed     DocumentStatus = "failed"
)

type ChunkingStrategy string

const (
	ChunkingFixed    ChunkingStrategy = "fixed"
	ChunkingMarkdown ChunkingStrategy = "markdown"
	ChunkingSentence ChunkingStrategy = "sentence"
)

func (s ChunkingStrategy) Normalize() (ChunkingStrategy, error) {
	switch s {
	case "":
		return ChunkingMarkdown, nil
	case ChunkingMarkdown, ChunkingSentence, ChunkingFixed:
		return s, nil
	default:
		return "", InvalidInput("strategy must be markdown, fixed, or sentence")
	}
}

func NormalizeTopK(k int) (int, error) {
	switch {
	case k == 0:
		return 5, nil
	case k < 0 || k > 50:
		return 0, InvalidInput("topK must be between 1 and 50")
	default:
		return k, nil
	}
}

type Document struct {
	ID           string             `json:"id"`
	FileName     string             `json:"fileName"`
	ContentType  string             `json:"contentType"`
	FileHash     string             `json:"fileHash"`
	FilePath     string             `json:"-"`
	Status       DocumentStatus     `json:"status"`
	ErrorMessage string             `json:"errorMessage,omitempty"`
	ChunkCount   int                `json:"chunkCount"`
	Strategies   []ChunkingStrategy `json:"strategies"`
	CreatedAt    time.Time          `json:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt"`
}

type Chunk struct {
	ID         string           `json:"id"`
	DocumentID string           `json:"documentId"`
	Strategy   ChunkingStrategy `json:"strategy"`
	Ordinal    int              `json:"ordinal"`
	Heading    string           `json:"heading,omitempty"`
	Text       string           `json:"text"`
	TokenCount int              `json:"tokenCount"`
	CreatedAt  time.Time        `json:"createdAt"`
}

type Citation struct {
	ChunkID    string  `json:"chunkId"`
	DocumentID string  `json:"documentId"`
	FileName   string  `json:"fileName"`
	Heading    string  `json:"heading,omitempty"`
	Text       string  `json:"text"`
	Score      float64 `json:"score"`
}

type LatencyBreakdown struct {
	EmbeddingMs  int64 `json:"embeddingMs"`
	RetrievalMs  int64 `json:"retrievalMs"`
	GenerationMs int64 `json:"generationMs"`
	TotalMs      int64 `json:"totalMs"`
}

type QuestionRun struct {
	ID        string           `json:"id"`
	Question  string           `json:"question"`
	Answer    string           `json:"answer"`
	Citations []Citation       `json:"citations"`
	Latency   LatencyBreakdown `json:"latency"`
	CreatedAt time.Time        `json:"createdAt"`
}

type EvalCase struct {
	ID                  string   `json:"id"`
	Question            string   `json:"question"`
	ReferenceAnswer     string   `json:"referenceAnswer"`
	ExpectedDocumentIDs []string `json:"expectedDocumentIds"`
	ExpectedChunkIDs    []string `json:"expectedChunkIds"`
}

type EvalDataset struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Cases     []EvalCase `json:"cases,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
}

type EvalMetric struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

type EvalRunCase struct {
	CaseID             string           `json:"caseId"`
	QuestionRun        QuestionRun      `json:"questionRun"`
	PrecisionAtK       *float64         `json:"precisionAtK"`
	Faithfulness       *float64         `json:"faithfulness"`
	FaithfulnessSource string           `json:"faithfulnessSource,omitempty"`
	Hallucinated       bool             `json:"hallucinated"`
	Latency            LatencyBreakdown `json:"latency"`
}

type EvalRun struct {
	ID          string           `json:"id"`
	DatasetID   string           `json:"datasetId"`
	Strategy    ChunkingStrategy `json:"strategy"`
	TopK        int              `json:"topK"`
	Status      string           `json:"status"`
	Metrics     []EvalMetric     `json:"metrics"`
	Cases       []EvalRunCase    `json:"cases,omitempty"`
	CreatedAt   time.Time        `json:"createdAt"`
	CompletedAt *time.Time       `json:"completedAt,omitempty"`
}
