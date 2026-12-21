.PHONY: dev api web test smoke check check-api

dev test smoke check:
	pnpm $@

api:
	pnpm --filter @trace/api dev

web:
	pnpm --filter @trace/web dev

check-api:
	@cd apps/api && files="$$(gofmt -l cmd internal integration)" && \
		if [ -n "$$files" ]; then echo "Run gofmt on these files"; echo "$$files"; exit 1; fi
	cd apps/api && go mod tidy -diff && go mod verify
	cd apps/api && go vet ./...
	cd apps/api && go test -race -count=1 ./...
