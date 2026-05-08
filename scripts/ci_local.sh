#!/usr/bin/env bash
# ci_local.sh — single source of truth for CI checks.
#
# Both the local Makefile (`make ci`) and the GitHub Actions workflows
# invoke this script so a green local run matches a green CI run.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

bold()   { printf '\033[1m%s\033[0m\n' "$*"; }
section(){ printf '\n\033[1;36m== %s ==\033[0m\n' "$*"; }

section "go mod tidy (must be clean)"
before_mod="$(sha256sum go.mod 2>/dev/null || shasum -a 256 go.mod)"
before_sum="$(sha256sum go.sum 2>/dev/null || shasum -a 256 go.sum 2>/dev/null || echo none)"
go mod tidy
after_mod="$(sha256sum go.mod 2>/dev/null || shasum -a 256 go.mod)"
after_sum="$(sha256sum go.sum 2>/dev/null || shasum -a 256 go.sum 2>/dev/null || echo none)"
if [[ "$before_mod" != "$after_mod" || "$before_sum" != "$after_sum" ]]; then
  echo "go.mod / go.sum not tidy. Run 'go mod tidy' and commit." >&2
  exit 1
fi

section "go vet"
go vet ./...

section "go build"
go build ./...

section "go test (-race -shuffle -coverprofile)"
go test -race -shuffle=on -coverprofile=cover.out -covermode=atomic ./...

section "coverage gate"
bash scripts/check_coverage.sh cover.out 75

section "golangci-lint"
if command -v golangci-lint >/dev/null; then
  golangci-lint run
else
  echo "WARN: golangci-lint not installed locally; skipping (CI installs it)." >&2
fi

section "TigerStyle: assertion density"
bash scripts/check_assertions.sh

section "TigerStyle: forbidden patterns"
bash scripts/check_forbidden.sh

section "govulncheck"
if command -v govulncheck >/dev/null; then
  govulncheck ./...
else
  echo "WARN: govulncheck not installed; skipping (CI installs it)." >&2
fi

section "gosec"
if command -v gosec >/dev/null; then
  gosec -severity=high -confidence=medium -quiet ./...
else
  echo "WARN: gosec not installed; skipping (CI installs it)." >&2
fi

bold "✓ all CI checks passed"
