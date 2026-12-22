#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors

# Resolve legacy redirects and supersession edges. ADR prose is free to change.
set -euo pipefail
ADR_DIR="$(cd "$(dirname "$0")/../docs/adr" && pwd)"
check_fail() { echo "$*" >&2; exit 1; }
for stub in "$ADR_DIR"/[0-9][0-9][0-9][0-9]-*.md; do
  [ -f "$stub" ] || continue
  # Extract the actual markdown link TARGET (the part in parentheses),
  # not the display text. Defensive against future stub-format changes
  # where display text might diverge from target.
  target=$(sed -nE 's@.*\[[^]]+\]\((holomush-[a-z0-9-]+\.md)\).*@\1@p' "$stub" | head -1)
  if [ -z "$target" ]; then
    check_fail "$stub: no markdown link target found in stub body"
    continue
  fi
  if [ ! -f "$ADR_DIR/$target" ]; then
    check_fail "$stub: links to missing $target"
  fi
done

for f in "$ADR_DIR"/holomush-*-*.md; do
  [ -f "$f" ] || continue
  status=$(grep -E '^\*\*Status:\*\*\s+Superseded by\s+holomush-' "$f" | head -1 || true)
  [ -n "$status" ] || continue
  superseder=$(echo "$status" | grep -oE 'holomush-[a-z0-9]+')
  if ! ls "$ADR_DIR/$superseder"-*.md >/dev/null 2>&1; then
    check_fail "$f: Status says superseded by $superseder, but no $superseder-*.md file exists"
  fi
done
