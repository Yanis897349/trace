# Reproduce an evaluation

For a single case, enter a question in the workbench, choose the expected document and optionally supply a reference answer. **Run evaluation** asks the question again. It scores that new answer.

For a repeatable comparison, keep the same dataset ID, documents, model and K. Re-upload each file with each strategy before comparing them. Use document labels across strategies because chunk IDs differ.

## API example

Run this against a [local instance](../README.md#run-locally) with `curl` and `jq` installed.

```sh
api=http://127.0.0.1:8080/api
doc=$(printf 'The orchard has 17 apple trees.\n' |
  curl -fsS -F 'file=@-;filename=orchard.txt' -F strategy=markdown "$api/documents" |
  jq -er .id)

dataset=$(jq -n --arg id "$doc" '{
  name: "Orchard",
  cases: [{
    question: "How many apple trees does the orchard have?",
    referenceAnswer: "17",
    expectedDocumentIds: [$id]
  }]
}' | curl -fsS --json @- "$api/evals/datasets" | jq -er .id)

jq -n --arg id "$dataset" '{datasetId: $id, strategy: "markdown", topK: 1}' |
  curl -fsS --json @- "$api/evals/runs" |
  jq '{id, metrics, cases}'
```

`GET /api/documents/{id}` returns the file metadata and chunks. `POST /api/questions` accepts `question`, `strategy` and `topK`. `GET /api/evals/runs` returns summaries. Request `GET /api/evals/runs/{id}` for the per-case evidence, answers and scoring sources.

## Reading the result

- **Precision at K** divides matching passages by the number returned, up to K. An expected document or chunk ID counts as a match. Zero returned passages score zero. Cases without labels are excluded.
- **Faithfulness** averages the model judge's support scores from 0 to 1. On a failed or invalid reply, `faithfulnessSource` is `word_overlap` and the score is the fraction of distinct answer words found in the evidence. Lexical overlap cannot establish factual accuracy. `heuristic_fraction` reports how often this fallback ran.
- **Flagged answers** (`hallucination_rate`) measures the share of scored answers below 0.55. Inspect their passages before drawing conclusions.
- **Abstentions** count responses that say only “not enough information”. They contribute to retrieval precision and latency, and have no faithfulness score. Metrics without eligible cases are omitted.
- **Mean latency** covers embedding, retrieval and answer generation in milliseconds. It excludes judging.

A small dataset can expose a regression. A single correct answer gives little evidence about performance on other documents. The [scoring functions](../apps/api/internal/eval/metrics.go) and [tests](../apps/api/internal/eval/service_test.go) define the calculations.
