#!/usr/bin/env bash
# Validates that commit subjects follow the Conventional Commits format that
# CONTRIBUTING.md documents. Replaces the prose rules in AGENTS.md/CONTRIBUTING.md
# with a check that CI actually runs.
#
# Usage: check_commit_messages.sh [REVISION_RANGE]
#   Defaults to origin/main..HEAD. Merge commits are skipped.
set -euo pipefail

range="${1:-origin/main..HEAD}"
root="$(cd "$(dirname "$0")/.." && pwd)"
config="$root/openspec/config.yaml"
# Scopes are read from openspec/config.yaml when declared there, so the rule
# lives in one machine-readable place instead of being copied into three docs.
allowed_scopes="core app discovery transport storage bridge ffi ui"
if [ -f "$config" ]; then
  yaml_scopes="$(sed -nE 's/^[[:space:]]*scopes:[[:space:]]*\[(.*)\][[:space:]]*$/\1/p' "$config" | head -1)"
  if [ -n "$yaml_scopes" ]; then
    allowed_scopes="$(printf '%s' "$yaml_scopes" | tr -d ' "' | tr ',' ' ')"
  fi
fi
subject_re='^(feat|fix|docs|style|refactor|perf|test|chore|ci|build|revert)(\([a-z0-9-]+\))?!?: .+'

if ! git rev-parse --verify --quiet "${range%%..*}" >/dev/null; then
  echo "check_commit_messages: cannot resolve range '$range'" >&2
  exit 2
fi

fail=0
while IFS= read -r subject; do
  [ -z "$subject" ] && continue

  if ! [[ "$subject" =~ $subject_re ]]; then
    echo "✗ not Conventional Commits: $subject" >&2
    fail=1
    continue
  fi

  if [[ "$subject" =~ ^[a-z]+\(([a-z0-9-]+)\) ]]; then
    scope="${BASH_REMATCH[1]}"
    known=0
    for s in $allowed_scopes; do
      [ "$s" = "$scope" ] && known=1
    done
    if [ "$known" -eq 0 ]; then
      echo "✗ unknown scope '$scope' in: $subject" >&2
      fail=1
    fi
  fi
done < <(git log --no-merges --format='%s' "$range")

if [ "$fail" -ne 0 ]; then
  echo "See CONTRIBUTING.md for the accepted types and scopes." >&2
fi
exit "$fail"
