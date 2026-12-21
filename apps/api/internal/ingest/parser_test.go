package ingest

import (
	"errors"
	"strings"
	"testing"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

func TestReadTextChecksDecodedSizeAndEncoding(t *testing.T) {
	for name, value := range map[string]string{
		"binary": "Trace\x00", "non-UTF8": "bad\xff", "too large": strings.Repeat("x", maxExtractedBytes+1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := readText(strings.NewReader(value)); !errors.Is(err, core.ErrInvalidInput) {
				t.Errorf("expected input error, got %v", err)
			}
		})
	}
	text, err := readText(strings.NewReader("  Paris\n北京  "))
	if err != nil || text != "Paris\n北京" {
		t.Fatalf("got %q, %v", text, err)
	}
}
