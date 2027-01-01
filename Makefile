# Uso: make help
.DEFAULT_GOAL := help

COVERAGE_FILE := coverage.out

.PHONY: help
help: ## Muestra esta ayuda
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

.PHONY: generate
generate: ## Regenera los mocks (mockery)
	go generate ./...

.PHONY: lint
lint: ## Corre golangci-lint con la config de maratori
	golangci-lint run ./...

.PHONY: lint-fix
lint-fix: ## Corre golangci-lint y arregla lo que pueda automáticamente
	golangci-lint fmt ./...
	golangci-lint run --fix ./...

.PHONY: test
test: ## Corre los tests con el detector de carreras
	go test -race ./...

.PHONY: cover
cover: ## Corre los tests y muestra el coverage por función
	go test -race -coverprofile=$(COVERAGE_FILE) ./client/...
	go tool cover -func=$(COVERAGE_FILE)

.PHONY: check
check: generate lint test ## Regenera, lintea y testea (lo que correría CI)
