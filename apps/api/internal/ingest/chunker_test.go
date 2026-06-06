package ingest

import (
	"testing"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

func TestMarkdownChunksKeepHeadingContext(t *testing.T) {
	chunks := Chunk("doc_1", "# Install\nTrace runs locally.\n\n# Evaluate\nMeasure faithfulness and latency.", ChunkOptions{
		Strategy: core.ChunkingMarkdown,
		Size:     10,
	})

	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	if chunks[0].Heading != "Install" || chunks[1].Heading != "Evaluate" {
		t.Fatalf("unexpected headings: %#v", chunks)
	}
}

func TestFixedChunksOverlap(t *testing.T) {
	chunks := Chunk("doc_1", "one two three four five six seven", ChunkOptions{
		Strategy: core.ChunkingFixed,
		Size:     4,
		Overlap:  2,
	})

	if len(chunks) != 3 {
		t.Fatalf("expected 3 chunks, got %d", len(chunks))
	}
	if chunks[1].Text != "three four five six" {
		t.Fatalf("unexpected overlap chunk %q", chunks[1].Text)
	}
}
