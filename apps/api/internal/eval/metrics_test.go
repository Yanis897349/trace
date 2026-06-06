package eval

import (
	"testing"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

func TestPrecisionAtKMatchesExpectedChunksAndDocuments(t *testing.T) {
	got := PrecisionAtK([]core.Citation{
		{ChunkID: "chunk_a", DocumentID: "doc_a"},
		{ChunkID: "chunk_b", DocumentID: "doc_b"},
	}, []string{"doc_b"}, []string{"chunk_a"})

	if got != 1 {
		t.Fatalf("expected perfect precision, got %f", got)
	}
}

func TestHallucinatedUsesFaithfulnessThreshold(t *testing.T) {
	if !Hallucinated("Trace supports OCR.", 0.2) {
		t.Fatal("expected low-faithfulness answer to be hallucinated")
	}
	if Hallucinated("not enough information", 0) {
		t.Fatal("refusal should not be marked hallucinated")
	}
}
