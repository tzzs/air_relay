#!/usr/bin/env bash
# Enforces the OpenSpec change layout that the repository docs describe:
# every change (active or archived) must carry the full artifact set produced
# by the spec-driven schema (proposal -> specs -> design -> tasks).
#
# This replaces the "OpenSpec 工作流程" prose in CLAUDE.md/AGENTS.md with a
# check. It does not validate spec *content* (that needs the openspec CLI and
# the repository's existing specs do not currently pass `openspec validate`).
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
config="$root/openspec/config.yaml"
fail=0

if [ ! -f "$config" ]; then
  echo "✗ missing openspec/config.yaml" >&2
  exit 1
fi
if ! grep -qE '^schema:[[:space:]]*[^[:space:]]+' "$config"; then
  echo "✗ openspec/config.yaml does not declare a schema" >&2
  fail=1
fi

check_change() {
  local d="$1" name
  name="$(basename "$d")"
  for f in .openspec.yaml proposal.md design.md tasks.md; do
    if [ ! -f "$d/$f" ]; then
      echo "✗ change '$name' is missing $f" >&2
      fail=1
    fi
  done
  if ! compgen -G "$d/specs/*/spec.md" >/dev/null; then
    echo "✗ change '$name' has no specs/*/spec.md" >&2
    fail=1
  fi
}

for d in "$root"/openspec/changes/*/; do
  [ -d "$d" ] || continue
  [ "$(basename "$d")" = "archive" ] && continue
  check_change "${d%/}"
done

for d in "$root"/openspec/changes/archive/*/; do
  [ -d "$d" ] || continue
  check_change "${d%/}"
done

exit "$fail"
