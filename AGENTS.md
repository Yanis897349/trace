# Working on Trace

Install with `pnpm install --frozen-lockfile`. Use the root commands below. The API runs from `apps/api`, so its relative data paths start there.

| Change | Start here | Focused check |
| --- | --- | --- |
| Upload, deduplication, deletion | [ingest](apps/api/internal/ingest), [store](apps/api/internal/store) | `cd apps/api && go test -race ./internal/ingest ./internal/httpapi` |
| Retrieval or provider adapter | [rag](apps/api/internal/rag), [vector](apps/api/internal/vector), [provider](apps/api/internal/provider) | `make check-api` |
| Scoring or result schema | [metric definitions](docs/evaluation.md), [eval](apps/api/internal/eval), [web types](apps/web/src/lib/types.ts) | `cd apps/api && go test ./internal/eval ./internal/httpapi` |
| Workbench | [components](apps/web/src/app/_components), [client](apps/web/src/lib/api.ts) | `pnpm check:web` |

## Contracts

- A content hash owns one upload. Commit new chunks and the document count together. A failed strategy must leave prior strategies usable.
- Qdrant ranks point IDs. SQLite supplies citation text in that order. Keep document bodies, filenames and headings out of new vector payloads.
- Keep empty lists as arrays. Change the Go JSON contract, TypeScript types and the browser flow together.
- Give malformed judge replies a visible fallback. Preserve the distinction between an abstention, a missing score and a score of zero.
- Use synthetic input, temporary SQLite files and the test model for automated tests. Keep personal documents, provider keys and Playwright traces out of commits.

## Before handoff

Install Chromium once with `pnpm --filter @trace/web exec playwright install chromium`. Run `pnpm check` and `git diff --check`. The browser test owns port 3100 and starts a fresh Go API per viewport.

Both CI jobs read the Go version from [go.mod](apps/api/go.mod). After a Go or dependency update, run `(cd apps/api && govulncheck ./...)` and `pnpm audit` from the root.

For adapter changes, start Qdrant with `docker compose up -d --wait qdrant` and run `TRACE_TEST_QDRANT_URL=http://127.0.0.1:6333 make check-api`. The integration test creates and removes a unique collection. Report any skipped external checks and changes to stored data.
