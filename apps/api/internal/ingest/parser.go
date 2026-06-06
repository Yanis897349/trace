package ingest

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func ExtractText(ctx context.Context, path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".txt", ".md", ".markdown":
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(b)), nil
	case ".pdf":
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "pdftotext", "-layout", path, "-")
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("extract selectable PDF text with pdftotext: %w, OCR is out of scope for Trace", err)
		}
		text := strings.TrimSpace(string(out))
		if text == "" {
			return "", fmt.Errorf("pdf contains no selectable text, OCR is out of scope for Trace")
		}
		return text, nil
	default:
		return "", fmt.Errorf("unsupported file type %q", ext)
	}
}
