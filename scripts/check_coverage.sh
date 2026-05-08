#!/usr/bin/env bash
# check_coverage.sh — enforce a coverage floor on testable internal packages.
#
# Usage: check_coverage.sh <cover.out> <min-percent>
#
# We deliberately exclude packages whose surface is dominated by calls into
# the live discordgo session (cmd/bot entrypoint, infrastructure/discord
# dispatch) — those need an integration test against a real Discord
# application and are not meaningfully covered by unit tests. The remaining
# packages are the ones the floor applies to.

set -euo pipefail

profile="${1:?cover profile required}"
min="${2:?min percentage required}"

if [[ ! -f "$profile" ]]; then
  echo "coverage profile not found: $profile" >&2
  exit 1
fi

# Filter the profile to in-scope packages: every module package except
# cmd/ (entrypoint, exercised end-to-end) and infrastructure/discord/
# (dispatch surface that requires a live discordgo session).
filtered=$(mktemp)
trap 'rm -f "$filtered"' EXIT

head -1 "$profile" > "$filtered"
grep -E '^github\.com/supesu/discord-bot/' "$profile" \
  | grep -vE '^github\.com/supesu/discord-bot/cmd/' \
  | grep -vE '^github\.com/supesu/discord-bot/infrastructure/discord/' \
  >> "$filtered" || true

# Compute aggregate coverage on the filtered profile.
pct=$(go tool cover -func="$filtered" \
  | awk '/^total:/ { gsub(/%/,"",$3); print $3 }')

if [[ -z "$pct" ]]; then
  echo "could not compute coverage" >&2
  exit 1
fi

printf 'coverage on testable internal packages: %s%% (floor: %s%%)\n' "$pct" "$min"

# bash float compare via awk
ok=$(awk -v p="$pct" -v m="$min" 'BEGIN { print (p+0 >= m+0) ? 1 : 0 }')
if [[ "$ok" -ne 1 ]]; then
  echo "ERROR: coverage below floor" >&2
  echo "Per-function detail (sorted, lowest first):" >&2
  go tool cover -func="$filtered" | sort -k3 -n >&2
  exit 1
fi
echo "OK: coverage above floor"
