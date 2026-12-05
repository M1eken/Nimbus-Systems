# Developer entry points. CI runs the same targets, so "works on my machine"
# and "works in CI" mean the same thing.
.DEFAULT_GOAL := help
.PHONY: help build test lint vuln fmt check spikes-test

help: ## Show this help
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

build: ## Build the nimbusctl binary into ./bin
	CGO_ENABLED=0 go build -trimpath -o bin/nimbusctl ./cmd/nimbusctl

test: ## Run all tests with the race detector
	go test -race -cover ./...

lint: ## Run golangci-lint
	golangci-lint run

vuln: ## Scan dependencies and stdlib for known vulnerabilities
	govulncheck ./...

fmt: ## Format code
	gofmt -s -w .

check: fmt lint test vuln build ## Everything CI does, locally

spikes-test: ## Test only the throwaway spikes
	go test -race ./spikes/...
