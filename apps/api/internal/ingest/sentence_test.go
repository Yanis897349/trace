package ingest

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

func TestSentenceWindows(t *testing.T) {
	for _, tt := range []struct {
		name, text    string
		size, overlap int
		want          []string
	}{
		{"tail", "Trace runs locally. No upload required", 4, 0, []string{"Trace runs locally.", "No upload required"}},
		{"exact boundary", "One two. Three four!", 4, 1, []string{"One two. Three four!"}},
		{"bounded overlap", "One two. Three four! Five six?", 4, 1, []string{"One two. Three four!", "four! Five six?"}},
		{"long sentence", "one two three four five six. End", 3, 1, []string{"one two three", "three four five", "five six. End"}},
		{"progress", "Yes. No. one two three four", 3, 2, []string{"Yes. No. one", "No. one two", "one two three", "two three four"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			chunks := Chunk("doc", tt.text, ChunkOptions{Strategy: core.ChunkingSentence, Size: tt.size, Overlap: tt.overlap})
			var got []string
			for i, c := range chunks {
				if c.Ordinal != i || c.DocumentID != "doc" || c.Strategy != core.ChunkingSentence || c.TokenCount != len(strings.Fields(c.Text)) {
					t.Fatalf("invalid chunk %+v", c)
				}
				got = append(got, c.Text)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
