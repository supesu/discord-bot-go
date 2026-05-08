SHELL        := bash
.SHELLFLAGS  := -eu -o pipefail -c
.DEFAULT_GOAL := help

PKG          := github.com/supesu/discord-bot
BIN          := bin/bot
GO           := go
GOFLAGS      := -trimpath
LDFLAGS      := -s -w \
                -X $(PKG)/infrastructure/buildinfo.Version=$(shell git describe --tags --always --dirty 2>/dev/null || echo dev) \
                -X $(PKG)/infrastructure/buildinfo.Commit=$(shell git rev-parse --short HEAD 2>/dev/null || echo dev) \
                -X $(PKG)/infrastructure/buildinfo.Date=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)

GOLANGCI_LINT_VERSION := v2.12.2
GOVULNCHECK_VERSION   := latest
GOSEC_VERSION         := latest

COVER_PROFILE := cover.out
COVER_MIN     := 75

.PHONY: help
help: ## Show this help.
	@awk 'BEGIN{FS=":.*##"; printf "\nTargets:\n"} /^[a-zA-Z0-9_.-]+:.*##/ { printf "  %-22s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

.PHONY: tidy
tidy: ## go mod tidy
	$(GO) mod tidy

.PHONY: build
build: ## Build the bot binary into $(BIN) (default: ./bin/bot; override with BIN=path)
	@mkdir -p $(dir $(BIN))
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/bot

.PHONY: run
run: ## Run the bot from source (uses your env)
	$(GO) run ./cmd/bot

.PHONY: test
test: ## Run tests with race + atomic coverage
	$(GO) test -race -shuffle=on -coverprofile=$(COVER_PROFILE) -covermode=atomic ./...

.PHONY: cover-report
cover-report: test ## Open coverage report in the browser
	$(GO) tool cover -html=$(COVER_PROFILE)

.PHONY: cover-check
cover-check: test ## Fail if coverage on testable internal pkgs < $(COVER_MIN)%
	@bash scripts/check_coverage.sh $(COVER_PROFILE) $(COVER_MIN)

.PHONY: vet
vet: ## go vet
	$(GO) vet ./...

.PHONY: lint
lint: ## golangci-lint run (full ruleset)
	@command -v golangci-lint >/dev/null || { \
	  echo "golangci-lint not found. Install: https://golangci-lint.run/welcome/install/"; \
	  exit 1; \
	}
	golangci-lint run

.PHONY: lint-fix
lint-fix: ## Auto-fix what can be auto-fixed
	golangci-lint run --fix

.PHONY: vuln
vuln: ## govulncheck against the build
	@command -v govulncheck >/dev/null || $(GO) install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	govulncheck ./...

.PHONY: gosec
gosec: ## Security audit (HIGH severity only)
	@command -v gosec >/dev/null || $(GO) install github.com/securego/gosec/v2/cmd/gosec@$(GOSEC_VERSION)
	gosec -severity=high -confidence=medium -quiet ./...

.PHONY: tigerstyle
tigerstyle: ## Run TigerStyle-specific gates (length, complexity, assertion density, forbidden patterns)
	bash scripts/check_assertions.sh
	bash scripts/check_forbidden.sh

.PHONY: ci
ci: ## Full CI mirror: tidy, vet, lint, test, cover-check, vuln, gosec, tigerstyle
	bash scripts/ci_local.sh

.PHONY: docker
docker: ## Build the distroless container image
	docker build -t discord-bot:dev .

.PHONY: clean
clean: ## Remove build artifacts and coverage files
	rm -rf bin dist $(COVER_PROFILE) coverage.html
