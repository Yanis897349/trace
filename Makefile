.PHONY: dev api web test smoke

dev:
	pnpm dev

api:
	cd apps/api && go run ./cmd/trace-api

web:
	pnpm --filter @trace/web dev

test:
	cd apps/api && go test ./...
	pnpm test

smoke:
	cd apps/api && go test ./...
	pnpm --filter @trace/web lint
	pnpm --filter @trace/web typecheck
