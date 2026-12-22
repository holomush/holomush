#!/usr/bin/env bats
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors

setup_file() {
  if [ ! -f "mise.toml" ]; then
    echo "ERROR: bats must be invoked from the repo root (try 'mise run test:bats')." >&2
    exit 1
  fi
}

setup() {
  REPO_ROOT="$(cd "$BATS_TEST_DIRNAME/../.." && pwd)"
  IA_SCRIPT="$REPO_ROOT/scripts/check-docs-ia.sh"
}

@test "docs IA invariants pass: parity/one-bucket/retired/branding/nav (INV-1/2/3/5/6)" {
  [ -d "$REPO_ROOT/site/dist" ] || skip "site/dist not built — run 'mise run docs:build' first (CI builds it before this suite)"
  run bash "$IA_SCRIPT"
  [ "$status" -eq 0 ]
}
