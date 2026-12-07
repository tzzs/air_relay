#!/usr/bin/env bash
# Enforces gofmt on files changed by a revision range, without requiring a
# one-off reformat of the whole tree. This is the executable form of the
# "Go: use gofmt" rule that AGENTS.md used to state in prose.
#
# Usage: check_format.sh [REVISION_RANGE]   (default: origin/main..HEAD)
set -euo pipefail

range="${1:-origin/main..HEAD}"
root="$(cd "$(dirname "$0")/.." && pwd)"

files=()
while IFS= read -r f; do
  [ -n "$f" ] && files+=("$f")
done < <(git -C "$root" diff --name-only --diff-filter=ACM "$range" -- '*.go')
if [ "${#files[@]}" -eq 0 ]; then
  echo "check_format: no changed Go files in $range"
  exit 0
fi

cd "$root"
bad="$(gofmt -l "${files[@]}")"
if [ -n "$bad" ]; then
  echo "✗ gofmt required for:" >&2
  printf '%s\n' "$bad" >&2
  exit 1
fi

echo "check_format: ${#files[@]} changed Go file(s) are gofmt-clean"
