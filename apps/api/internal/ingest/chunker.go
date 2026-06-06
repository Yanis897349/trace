package ingest

import (
	"regexp"
	"strings"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

type ChunkOptions struct {
	Strategy core.ChunkingStrategy
	Size     int
	Overlap  int
}

var sentenceSplit = regexp.MustCompile(`(?m)([^.!?]+[.!?])`)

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
	switch opts.Strategy {
	case core.ChunkingMarkdown:
		return markdownChunks(documentID, text, opts)
	case core.ChunkingSentence:
		return sentenceChunks(documentID, text, opts)
	default:
		opts.Strategy = core.ChunkingFixed
		return fixedChunks(documentID, text, opts, "")
	}
}

func fixedChunks(documentID, text string, opts ChunkOptions, heading string) []core.Chunk {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	step := opts.Size - opts.Overlap
	if step <= 0 {
		step = opts.Size
	}
	var chunks []core.Chunk
	for start := 0; start < len(words); start += step {
		end := start + opts.Size
		if end > len(words) {
			end = len(words)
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
		if body == "" {
			return
		}
		parts := fixedChunks(documentID, body, opts, heading)
		for _, part := range parts {
			part.Ordinal = len(chunks)
			chunks = append(chunks, part)
		}
		section = nil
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
		return fixedChunks(documentID, text, opts, "")
	}
	return chunks
}

func sentenceChunks(documentID, text string, opts ChunkOptions) []core.Chunk {
	matches := sentenceSplit.FindAllString(text, -1)
	if len(matches) == 0 {
		return fixedChunks(documentID, text, opts, "")
	}
	var chunks []core.Chunk
	var current []string
	flush := func() {
		if len(current) == 0 {
			return
		}
		body := strings.TrimSpace(strings.Join(current, " "))
		chunks = append(chunks, core.Chunk{
			ID:         core.NewID(),
			DocumentID: documentID,
			Strategy:   core.ChunkingSentence,
			Ordinal:    len(chunks),
			Text:       body,
			TokenCount: len(strings.Fields(body)),
		})
		if opts.Overlap > 0 && len(current) > 1 {
			current = current[len(current)-1:]
		} else {
			current = nil
		}
	}
	for _, sentence := range matches {
		current = append(current, strings.TrimSpace(sentence))
		if len(strings.Fields(strings.Join(current, " "))) >= opts.Size {
			flush()
		}
	}
	flush()
	return chunks
}
