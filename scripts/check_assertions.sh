#!/usr/bin/env bash
# check_assertions.sh — TigerStyle assertion density gate.
#
# Counts assert.* call sites in non-test Go files under
# infrastructure/ and usecases/, and requires at least
# ASSERTIONS_PER_KLOC per 1000 lines of code in the packages covered.
# Default is intentionally modest (8 per kLOC ≈ one assertion per ~125
# lines) to encourage assertions without becoming performative.
#
# Excluded packages:
#   - infrastructure/assert (it IS the assertion library)
#   - infrastructure/buildinfo (constants only)
#   - infrastructure/logger (delegates to zap)
# Excluded layers entirely:
#   - domain/ (pure types; Go's type system is the assertion)
#   - api/ (thin wiring; should be exercised end-to-end, not asserted)

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

ASSERTIONS_PER_KLOC="${ASSERTIONS_PER_KLOC:-8}"

mapfile -t files < <(
  find infrastructure usecases -type f -name '*.go' \
    -not -name '*_test.go' \
    -not -path 'infrastructure/assert/*' \
    -not -path 'infrastructure/buildinfo/*' \
    -not -path 'infrastructure/logger/*' \
    | sort
)

if [[ ${#files[@]} -eq 0 ]]; then
  echo "no source files to scan; skipping" >&2
  exit 0
fi

# Total non-blank, non-comment-only lines across the in-scope files.
loc=$(awk '
  BEGIN { in_block = 0 }
  {
    line = $0
    # strip block comments crudely
    if (in_block) {
      if (index(line, "*/") > 0) { in_block = 0 }
      next
    }
    if (match(line, /^[[:space:]]*\/\*/)) {
      if (index(line, "*/") == 0) { in_block = 1 }
      next
    }
    sub(/^[[:space:]]+/, "", line)
    if (line == "")            next
    if (line ~ /^\/\//)        next
    print line
  }
' "${files[@]}" | wc -l | tr -d ' ')

# Count distinct call sites of assert.<func>(.
count=$(grep -hE '(^|[^[:alnum:]_])assert\.(True|False|Equal|NotNil|NotEmpty|InRange)\(' "${files[@]}" | wc -l | tr -d ' ')

if (( loc == 0 )); then
  echo "no LOC counted; skipping" >&2
  exit 0
fi

# density = count * 1000 / loc, integer math
density=$(( count * 1000 / loc ))
required=${ASSERTIONS_PER_KLOC}

printf 'assertions=%d  loc=%d  density=%d/kloc  required=%d/kloc\n' \
  "$count" "$loc" "$density" "$required"

if (( density < required )); then
  cat >&2 <<EOF
ERROR: TigerStyle assertion-density gate failed.
  density: ${density}/kloc
  required: ${required}/kloc
Add assert.True/False/Equal/NotNil/NotEmpty/InRange calls to infrastructure/ + usecases/ code.
See infrastructure/assert/assert.go for the API.
EOF
  exit 1
fi
echo "OK: assertion density above floor"
