#!/usr/bin/env bash
# Keeps `make help` honest. AGENTS.md used to repeat the command list; the
# Makefile's own help output is the single source of truth, but only if it
# cannot advertise targets that do not exist.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
makefile="$root/Makefile"
fail=0

if [ ! -f "$makefile" ]; then
  echo "✗ missing Makefile" >&2
  exit 1
fi

help_out="$(make -C "$root" --no-print-directory help)"

while IFS= read -r target; do
  [ -z "$target" ] && continue
  if ! grep -qE "^${target}:" "$makefile"; then
    echo "✗ 'make help' advertises '$target' but no such rule exists" >&2
    fail=1
  fi
done < <(printf '%s\n' "$help_out" | sed -nE 's/^  ([a-zA-Z][a-zA-Z0-9_-]*)[[:space:]]+-.*/\1/p')

while IFS= read -r target; do
  for t in $target; do
    if ! grep -qE "^${t}:" "$makefile"; then
      echo "✗ .PHONY lists '$t' but no such rule exists" >&2
      fail=1
    fi
  done
done < <(sed -nE 's/^\.PHONY:[[:space:]]*(.*)$/\1/p' "$makefile")

exit "$fail"
