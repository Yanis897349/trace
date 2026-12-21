package eval

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Yanis897349/trace/apps/api/internal/core"
	"github.com/Yanis897349/trace/apps/api/internal/provider"
	"github.com/Yanis897349/trace/apps/api/internal/rag"
	"github.com/Yanis897349/trace/apps/api/internal/store"
	"github.com/Yanis897349/trace/apps/api/internal/vector"
)

type testJudge struct {
	provider.Fake
	response string
	err      error
}

func (j testJudge) Chat(context.Context, []provider.Message, string) (string, error) {
	return j.response, j.err
}

func TestJudgeSeparatesZeroFromBadScores(t *testing.T) {
	for _, tt := range []struct {
		response string
		want     float64
		source   string
	}{
		{`{"faithfulness":0}`, 0, "judge"},
		{`{"faithfulness":0.74}`, 0.74, "judge"},
		{`{"faithfulness":-2}`, 0.5, "word_overlap"},
		{`{"faithfulness":1.1}`, 0.5, "word_overlap"},
		{`{"faithfulness":null}`, 0.5, "word_overlap"},
		{`{}`, 0.5, "word_overlap"},
		{`{"faithfulness":1} trailing text`, 0.5, "word_overlap"},
	} {
		s := Service{Judge: testJudge{response: tt.response}}
		score, source := s.judgeFaithfulness(context.Background(), "Paris 2027 [abc]", "", []core.Citation{{ChunkID: "abc", Text: "Paris 2026"}})
		if score != tt.want || source != tt.source {
			t.Errorf("%s returned %g via %s", tt.response, score, source)
		}
	}
}

func TestSummaryUsesOnlyLabeledAndAnsweredCases(t *testing.T) {
	one := 1.0
	score := 0.4
	metrics := summarize([]core.EvalRunCase{
		{PrecisionAtK: &one, FaithfulnessSource: "abstention", Latency: core.LatencyBreakdown{TotalMs: 25}},
		{Faithfulness: &score, FaithfulnessSource: "word_overlap", Hallucinated: true, Latency: core.LatencyBreakdown{TotalMs: 75}},
	})
	got := map[string]float64{}
	for _, m := range metrics {
		got[m.Name] = m.Value
	}
	want := map[string]float64{
		"retrieval_precision_at_k": 1, "answer_faithfulness": 0.4, "heuristic_fraction": 1, "abstention_rate": 0.5, "hallucination_rate": 1, "average_latency_ms": 50,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("metrics %v, want %v", got, want)
	}
	if got := summarize([]core.EvalRunCase{{FaithfulnessSource: "abstention"}}); len(got) != 2 {
		t.Fatalf("unlabeled abstention should only report rate and latency, got %v", got)
	}
}

func TestHeuristicRequiresWholeWordsAndExactAbstentions(t *testing.T) {
	if got := HeuristicFaithfulness("été port", []core.Citation{{Text: "Été portfolio"}}); got != 0.5 {
		t.Errorf("word overlap %v", got)
	}
	if !Hallucinated("Not enough information, but Paris is in Texas.", 0.1) {
		t.Error("a claim escaped the threshold")
	}
	if Hallucinated(" Not enough information. ", 0.1) {
		t.Error("abstention was flagged")
	}
}

type cancelingModel struct {
	provider.Fake
	cancel context.CancelFunc
}

func (m cancelingModel) Embeddings(ctx context.Context, _ []string) ([][]float32, error) {
	m.cancel()
	return nil, ctx.Err()
}

func TestCanceledEvalPersistsFailure(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, "file:"+filepath.Join(t.TempDir(), "trace.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	doc, err := db.CreateDocument(ctx, core.Document{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CommitChunks(ctx, doc.ID, []core.Chunk{{ID: "test", DocumentID: doc.ID, Strategy: core.ChunkingMarkdown}}); err != nil {
		t.Fatal(err)
	}
	active, cancel := context.WithCancel(ctx)
	defer cancel()
	svc := Service{Store: db, RAG: rag.Service{Store: db, Vector: vector.NewMemory(), Models: cancelingModel{cancel: cancel}}}
	dataset, err := svc.CreateDataset(ctx, core.EvalDataset{Cases: []core.EvalCase{{Question: "Capital?"}}})
	if err != nil {
		t.Fatal(err)
	}
	run, err := svc.Run(active, dataset.ID, "", 5)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected error %v", err)
	}
	stored, err := db.GetEvalRun(ctx, run.ID)
	if err != nil || stored.Status != "failed" || stored.CompletedAt == nil || stored.Metrics == nil {
		t.Fatalf("stored run %+v, %v", stored, err)
	}
}
