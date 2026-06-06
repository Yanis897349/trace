package eval

import (
	"strings"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

func PrecisionAtK(citations []core.Citation, expectedDocumentIDs, expectedChunkIDs []string) float64 {
	if len(citations) == 0 {
		return 0
	}
	expectedDocs := set(expectedDocumentIDs)
	expectedChunks := set(expectedChunkIDs)
	if len(expectedDocs) == 0 && len(expectedChunks) == 0 {
		return 0
	}
	hits := 0
	for _, citation := range citations {
		if expectedChunks[citation.ChunkID] || expectedDocs[citation.DocumentID] {
			hits++
		}
	}
	return float64(hits) / float64(len(citations))
}

func HeuristicFaithfulness(answer string, citations []core.Citation) float64 {
	normalized := strings.ToLower(strings.TrimSpace(answer))
	if normalized == "" {
		return 0
	}
	if strings.Contains(normalized, "not enough information") {
		return 1
	}
	context := strings.ToLower(joinCitationText(citations))
	words := meaningfulWords(normalized)
	if len(words) == 0 || context == "" {
		return 0
	}
	hits := 0
	for _, word := range words {
		if strings.Contains(context, word) {
			hits++
		}
	}
	score := float64(hits) / float64(len(words))
	if score > 1 {
		return 1
	}
	return score
}

func Hallucinated(answer string, faithfulness float64) bool {
	return !strings.Contains(strings.ToLower(answer), "not enough information") && faithfulness < 0.55
}

func set(values []string) map[string]bool {
	out := map[string]bool{}
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			out[trimmed] = true
		}
	}
	return out
}

func joinCitationText(citations []core.Citation) string {
	var b strings.Builder
	for _, citation := range citations {
		b.WriteString(citation.Text)
		b.WriteByte(' ')
	}
	return b.String()
}

func meaningfulWords(text string) []string {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return r < 'a' || r > 'z'
	})
	out := make([]string, 0, len(fields))
	stop := map[string]bool{"the": true, "and": true, "for": true, "with": true, "that": true, "this": true, "from": true, "only": true}
	for _, field := range fields {
		if len(field) > 3 && !stop[field] {
			out = append(out, field)
		}
	}
	return out
}
