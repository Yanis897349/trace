package ingest

import (
	"strings"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

type ChunkOptions struct {
	Strategy core.ChunkingStrategy
	Size     int
	Overlap  int
}

func Chunk(documentID, text string, opts ChunkOptions) []core.Chunk {
	if opts.Size <= 0 {
		opts.Size = 220
	}
	if opts.Overlap < 0 {
		opts.Overlap = 0
	}
	if opts.Overlap >= opts.Size {
		opts.Overlap = opts.Size / 4
	}
	if opts.Strategy == core.ChunkingMarkdown {
		return markdownChunks(documentID, text, opts)
	}
	if opts.Strategy != core.ChunkingSentence {
		opts.Strategy = core.ChunkingFixed
	}
	return wordChunks(documentID, text, opts, "")
}

func wordChunks(documentID, text string, opts ChunkOptions, heading string) []core.Chunk {
	words := strings.Fields(text)
	var chunks []core.Chunk
	for start := 0; start < len(words); {
		end := min(start+opts.Size, len(words))
		if opts.Strategy == core.ChunkingSentence && end < len(words) {
			// Prefer a complete sentence, but always advance past the overlap.
			for i := end; i > start+opts.Overlap; i-- {
				word := strings.TrimRight(words[i-1], "\"'”’)]")
				if strings.HasSuffix(word, ".") || strings.HasSuffix(word, "!") || strings.HasSuffix(word, "?") {
					end = i
					break
				}
			}
		}
		chunks = append(chunks, core.Chunk{
			ID:         core.NewID(),
			DocumentID: documentID,
			Strategy:   opts.Strategy,
			Ordinal:    len(chunks),
			Heading:    heading,
			Text:       strings.Join(words[start:end], " "),
			TokenCount: end - start,
		})
		if end == len(words) {
			break
		}
		start = end - opts.Overlap
	}
	return chunks
}

func markdownChunks(documentID, text string, opts ChunkOptions) []core.Chunk {
	lines := strings.Split(text, "\n")
	var chunks []core.Chunk
	var heading string
	var section []string
	flush := func() {
		body := strings.TrimSpace(strings.Join(section, "\n"))
		section = nil
		if body == "" {
			return
		}
		parts := wordChunks(documentID, body, opts, heading)
		for _, part := range parts {
			part.Ordinal = len(chunks)
			chunks = append(chunks, part)
		}
	}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			flush()
			heading = strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			continue
		}
		section = append(section, line)
	}
	flush()
	if len(chunks) == 0 {
		return wordChunks(documentID, text, opts, "")
	}
	return chunks
}
