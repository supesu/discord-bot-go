#!/usr/bin/env bash
# check_forbidden.sh — fail on patterns that violate TigerStyle.
#
# Forbidden in non-test code under domain/, usecases/, infrastructure/,
# api/, and cmd/:
#   - panic(    : crashes are bugs; use assert + structured error returns.
#   - time.Sleep: real waits should be context cancellation or events.
#   - interface{}: prefer the `any` alias.
#   - init()    : magic side-effects on import; use explicit constructors.
#
# infrastructure/assert holds the assertion library and is exempt from the
# init() check via INIT_ALLOWLIST. Files holding registered defaults via
# init() can be exempted by listing them in INIT_ALLOWLIST.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

INIT_ALLOWLIST=(
  "infrastructure/assert/assert.go"
)

mapfile -t files < <(
  find domain usecases infrastructure api cmd -type f -name '*.go' -not -name '*_test.go' | sort
)

fail=0
report() {
  echo "ERROR: $1" >&2
  fail=1
}

# panic(
matches=$(grep -nHE '(^|[^[:alnum:]_])panic\(' "${files[@]}" || true)
if [[ -n "$matches" ]]; then
  report "panic( call sites found in non-test code:"
  echo "$matches" >&2
fi

# time.Sleep(
matches=$(grep -nHE '(^|[^[:alnum:]_])time\.Sleep\(' "${files[@]}" || true)
if [[ -n "$matches" ]]; then
  report "time.Sleep call sites found in non-test code:"
  echo "$matches" >&2
fi

# interface{}
matches=$(grep -nHE 'interface\{[[:space:]]*\}' "${files[@]}" || true)
if [[ -n "$matches" ]]; then
  report "interface{} found; use 'any' instead:"
  echo "$matches" >&2
fi

# init() funcs not in the allowlist
init_violations=""
for f in "${files[@]}"; do
  skip=0
  for allow in "${INIT_ALLOWLIST[@]}"; do
    if [[ "$f" == "$allow" ]]; then skip=1; break; fi
  done
  if (( skip )); then continue; fi
  if grep -nE '^func[[:space:]]+init\(\)' "$f" >/dev/null 2>&1; then
    init_violations+="$(grep -nE '^func[[:space:]]+init\(\)' "$f" | sed "s|^|$f:|")"$'\n'
  fi
done
if [[ -n "$init_violations" ]]; then
  report "init() function found outside the allowlist:"
  printf '%s' "$init_violations" >&2
fi

if (( fail )); then
  exit 1
fi
echo "OK: no forbidden patterns"
