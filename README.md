# Trace

Ask questions about local documents, inspect the retrieved passages, and check whether an answer drew on the source you expected.

[How indexing works](apps/api/internal/ingest/service.go) · [Evaluation metrics](docs/evaluation.md) · [Development checks](AGENTS.md)

## Run locally

Use [Go 1.26.12 or later](apps/api/go.mod), Node 22.13+ and the pnpm version in [package.json](package.json). Start Docker and Ollama. For PDFs, install Poppler's `pdftotext`.

```sh
pnpm install --frozen-lockfile
docker compose up -d --wait qdrant
ollama pull nomic-embed-text
ollama pull llama3.1:8b
pnpm dev
```

Open [the workbench](http://127.0.0.1:3000). The [API health check](http://127.0.0.1:8080/healthz) reports whether the HTTP server is up. Models and Qdrant are contacted on demand.

1. Upload a Markdown file, a UTF-8 text file or a PDF with selectable text. Requests are limited to 50 MiB and extracted text to 8 MiB. Scans need OCR before upload.
2. Ask a question with a known answer. Match each numbered reference to its passage. Top K limits the number of passages.
3. Select an expected source and run an evaluation. To compare chunking strategies, switch strategies and upload the same bytes again. Trace keeps one file and a separate index per strategy.

`pnpm dev` reads an optional root `.env`. See [.env.example](.env.example). If you change embedding model, use a fresh data directory and collection together, then reindex. Existing vectors from another model are incompatible even when the dimensions match.

## Data boundary

Trace is a single-user application without authentication. Keep the web app, API and Qdrant on loopback. A remote model provider receives the text sent for embedding, questions, retrieved passages and grading prompts.

By default, `apps/api/data/` holds uploads and SQLite history. Qdrant stores vectors, document IDs and strategies under `qdrant_storage/`. Older collections can contain full passages. Deleting a document removes its file, chunks and vectors. Saved questions and evaluations retain their answers and excerpts.

## Verify a change

```sh
pnpm --filter @trace/web exec playwright install chromium
pnpm check
```

This runs Go formatting, module checks, vet and race tests, web lint, type checks, unit tests, a production build and two browser flows. No model or API key is required. [CI](.github/workflows/ci.yml) also runs the document lifecycle against Qdrant.

[MIT license](LICENSE)
