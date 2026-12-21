package eval

import (
	"strconv"
	"strings"
	"unicode"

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

func isAbstention(answer string) bool {
	return strings.EqualFold(strings.TrimRight(strings.TrimSpace(answer), ".!"), "not enough information")
}

// HeuristicFaithfulness is a lexical fallback. It cannot establish entailment.
func HeuristicFaithfulness(answer string, citations []core.Citation) float64 {
	for i, c := range citations {
		answer = strings.ReplaceAll(answer, "["+strconv.Itoa(i+1)+"]", "")
		answer = strings.ReplaceAll(answer, "["+c.ChunkID+"]", "")
		if c.FileName != "" {
			answer = strings.ReplaceAll(answer, c.FileName, "")
		}
	}
	evidence := set(meaningfulWords(joinCitationText(citations)))
	words := set(meaningfulWords(answer))
	if len(words) == 0 {
		return 0
	}
	hits := 0
	for word := range words {
		if evidence[word] {
			hits++
		}
	}
	return float64(hits) / float64(len(words))
}

func Hallucinated(answer string, faithfulness float64) bool {
	return !isAbstention(answer) && faithfulness < 0.55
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
		b.WriteString(citation.Heading)
		b.WriteByte(' ')
		b.WriteString(citation.Text)
		b.WriteByte(' ')
	}
	return b.String()
}

func meaningfulWords(text string) []string {
	fields := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	stop := map[string]bool{"a": true, "an": true, "is": true, "it": true, "to": true, "in": true, "of": true, "the": true, "and": true, "for": true, "with": true, "that": true, "this": true, "from": true, "only": true}
	out := fields[:0]
	for _, field := range fields {
		if !stop[field] {
			out = append(out, field)
		}
	}
	return out
}

func summarize(cases []core.EvalRunCase) []core.EvalMetric {
	var precision, faithfulness, latency float64
	var labeled, answered, flagged, fallbacks int
	for _, c := range cases {
		if c.PrecisionAtK != nil {
			precision += *c.PrecisionAtK
			labeled++
		}
		if c.Faithfulness != nil {
			faithfulness += *c.Faithfulness
			answered++
			if c.Hallucinated {
				flagged++
			}
			if c.FaithfulnessSource == "word_overlap" {
				fallbacks++
			}
		}
		latency += float64(c.Latency.TotalMs)
	}
	var metrics []core.EvalMetric
	average := func(name string, sum float64, n int) {
		if n > 0 {
			metrics = append(metrics, core.EvalMetric{Name: name, Value: sum / float64(n)})
		}
	}
	average("retrieval_precision_at_k", precision, labeled)
	average("answer_faithfulness", faithfulness, answered)
	average("hallucination_rate", float64(flagged), answered)
	average("heuristic_fraction", float64(fallbacks), answered)
	average("abstention_rate", float64(len(cases)-answered), len(cases))
	average("average_latency_ms", latency, len(cases))
	return metrics
}
