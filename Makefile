GO ?= go

.PHONY: ci go-ci ts-ci secrets run

ci: go-ci ts-ci secrets

go-ci:
	test -z "$$(gofmt -l .)"
	$(GO) vet ./...
	$(GO) tool golangci-lint run ./...
	$(GO) test -race -count=1 ./...
	$(GO) tool govulncheck ./...

ts-ci:
	cd ts/outline && npm ci --no-audit --no-fund && npm run ci

# Scans the working tree and the whole history for keys and tokens.
secrets:
	gitleaks git --redact --no-banner .

run:
	$(GO) run ./cmd/coresrv
