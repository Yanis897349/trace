package eval

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/Yanis897349/trace/apps/api/internal/core"
	"github.com/Yanis897349/trace/apps/api/internal/provider"
	"github.com/Yanis897349/trace/apps/api/internal/rag"
	"github.com/Yanis897349/trace/apps/api/internal/store"
)

type Service struct {
	Store      *store.Store
	RAG        rag.Service
	Judge      provider.Client
	JudgeModel string
}

func (s Service) CreateDataset(ctx context.Context, dataset core.EvalDataset) (core.EvalDataset, error) {
	return s.Store.CreateEvalDataset(ctx, dataset)
}

func (s Service) Run(ctx context.Context, datasetID string, strategy core.ChunkingStrategy, topK int) (core.EvalRun, error) {
	if topK <= 0 {
		topK = 5
	}
	if strategy == "" {
		strategy = core.ChunkingMarkdown
	}
	dataset, err := s.Store.GetEvalDataset(ctx, datasetID)
	if err != nil {
		return core.EvalRun{}, err
	}

	run := core.EvalRun{
		ID:        core.NewID(),
		DatasetID: dataset.ID,
		Strategy:  strategy,
		TopK:      topK,
		Status:    "running",
		CreatedAt: time.Now().UTC(),
	}
	run, err = s.Store.SaveEvalRun(ctx, run)
	if err != nil {
		return run, err
	}

	var precisionSum, faithfulnessSum, totalLatency float64
	hallucinations := 0
	for _, c := range dataset.Cases {
		qr, err := s.RAG.Ask(ctx, rag.AskRequest{Question: c.Question, TopK: topK, Strategy: strategy})
		if err != nil {
			run.Status = "failed"
			if _, saveErr := s.Store.SaveEvalRun(ctx, run); saveErr != nil {
				return run, errors.Join(err, saveErr)
			}
			return run, err
		}
		precision := PrecisionAtK(qr.Citations, c.ExpectedDocumentIDs, c.ExpectedChunkIDs)
		faithfulness := s.judgeFaithfulness(ctx, qr.Answer, c.ReferenceAnswer, qr.Citations)
		hallucinated := Hallucinated(qr.Answer, faithfulness)
		if hallucinated {
			hallucinations++
		}
		precisionSum += precision
		faithfulnessSum += faithfulness
		totalLatency += float64(qr.Latency.TotalMs)
		run.Cases = append(run.Cases, core.EvalRunCase{
			CaseID:       c.ID,
			QuestionRun:  qr,
			PrecisionAtK: precision,
			Faithfulness: faithfulness,
			Hallucinated: hallucinated,
			Latency:      qr.Latency,
		})
	}
	count := float64(len(dataset.Cases))
	if count == 0 {
		count = 1
	}
	completed := time.Now().UTC()
	run.Status = "complete"
	run.CompletedAt = &completed
	run.Metrics = []core.EvalMetric{
		{Name: "retrieval_precision_at_k", Value: precisionSum / count},
		{Name: "answer_faithfulness", Value: faithfulnessSum / count},
		{Name: "hallucination_rate", Value: float64(hallucinations) / count},
		{Name: "average_latency_ms", Value: totalLatency / count},
	}
	return s.Store.SaveEvalRun(ctx, run)
}

func (s Service) ListRuns(ctx context.Context) ([]core.EvalRun, error) {
	return s.Store.ListEvalRuns(ctx)
}

func (s Service) GetRun(ctx context.Context, id string) (core.EvalRun, error) {
	return s.Store.GetEvalRun(ctx, id)
}

func (s Service) judgeFaithfulness(ctx context.Context, answer, reference string, citations []core.Citation) float64 {
	if s.Judge == nil {
		return HeuristicFaithfulness(answer, citations)
	}
	prompt := "Return compact JSON with a numeric faithfulness field from 0 to 1. Grade whether the answer is supported by evidence.\nReference: " +
		reference + "\nAnswer: " + answer + "\nEvidence: " + joinCitationText(citations)
	out, err := s.Judge.Chat(ctx, []provider.Message{
		{Role: "system", Content: "You are a strict RAG evaluator. Return only JSON."},
		{Role: "user", Content: prompt},
	}, s.JudgeModel)
	if err != nil {
		return HeuristicFaithfulness(answer, citations)
	}
	var parsed struct {
		Faithfulness float64 `json:"faithfulness"`
	}
	if err := json.NewDecoder(strings.NewReader(out)).Decode(&parsed); err != nil {
		return HeuristicFaithfulness(answer, citations)
	}
	if parsed.Faithfulness < 0 {
		return 0
	}
	if parsed.Faithfulness > 1 {
		return 1
	}
	return parsed.Faithfulness
}
