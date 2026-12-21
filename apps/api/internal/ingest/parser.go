package ingest

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

const maxExtractedBytes = 8 << 20

func ExtractText(ctx context.Context, path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".txt", ".md", ".markdown":
		file, err := os.Open(path)
		if err != nil {
			return "", err
		}
		defer file.Close()
		return readText(file)
	case ".pdf":
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "pdftotext", "-layout", path, "-")
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return "", err
		}
		if err = cmd.Start(); err != nil {
			return "", fmt.Errorf("start pdftotext: %w", err)
		}
		text, readErr := readText(stdout)
		if readErr != nil {
			cancel()
		}
		err = cmd.Wait()
		if readErr != nil {
			return "", readErr
		}
		if err != nil {
			return "", fmt.Errorf("extract PDF text: %w", err)
		}
		if text == "" {
			return "", core.InvalidInput("PDF contains no selectable text")
		}
		return text, nil
	default:
		return "", core.InvalidInput("unsupported file type")
	}
}

// Bound decompressed PDF output as well as plain text before splitting into words.
func readText(r io.Reader) (string, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxExtractedBytes+1))
	if err != nil {
		return "", err
	}
	if len(b) > maxExtractedBytes {
		return "", core.InvalidInput("extracted text exceeds 8 MiB")
	}
	if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return "", core.InvalidInput("expected UTF-8 text")
	}
	return string(bytes.TrimSpace(b)), nil
}
