#!/usr/bin/env bats
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors

#

setup() {
  REPO_ROOT_REAL="$(cd "$BATS_TEST_DIRNAME/../.." && pwd)"
  HELPER="$REPO_ROOT_REAL/scripts/pr-gate-paths.sh"
  TMPDIR_FIX="$(mktemp -d)"
}

teardown() {
  rm -rf "$TMPDIR_FIX"
}

gate() {
  printf '%s\n' "$@" | "$HELPER"
}

gate_empty() {
  printf '' | "$HELPER"
}

gate_with_root() {
  local root="$1"
  shift
  printf '%s\n' "$@" | env REPO_ROOT="$root" "$HELPER"
}

@test "docs-only diff is exempt" {
  run gate "site/index.md" "docs/x.md" ".planning/a/b.md" "README.md" "LICENSE" ".claude/rules/x.md"
  [ "$status" -eq 0 ]
}

@test "OpenSpec artifacts are exempt and other files under openspec are not" {
  run gate "openspec/changes/example/.openspec.yaml" "openspec/specs/a/spec.md"
  [ "$status" -eq 0 ]
  run gate "openspec/changes/example/.openspec.yaml" "openspec/x_test.go"
  [ "$status" -eq 10 ]
}

@test "nested modules, runtime locks and Docker changes are exempt" {
  run gate "go.mod" "a/b/go.mod" "mise.lock" "Dockerfile" "web/package.json" "compose.prod.yaml"
  [ "$status" -eq 0 ]
}

@test "repo-config diff under .github is exempt" {
  run gate ".github/workflows/ci.yaml" ".github/ISSUE_TEMPLATE/bug_report.yml" ".github/renovate.json"
  [ "$status" -eq 0 ]
}

@test ".github/CODEOWNERS alone is never exempt" {
  run gate ".github/CODEOWNERS"
  [ "$status" -eq 10 ]
  [[ "$output" == *"CODEOWNERS"* ]]
}

@test ".github/CODEOWNERS hidden among exempt .github files is still not exempt" {
  # The silent trap: the exclude query ALONE returns empty for this input, so a
  # matcher that omits the second positive CODEOWNERS query returns 0 here and
  # nothing errors. This case is the only thing that catches that.
  run gate ".github/CODEOWNERS" ".github/workflows/ci.yaml"
  [ "$status" -eq 10 ]
  [[ "$output" == *"CODEOWNERS"* ]]
}

@test "root CODEOWNERS alone is never exempt" {
  run gate "CODEOWNERS"
  [ "$status" -eq 10 ]
}

@test "docs/CODEOWNERS alone is never exempt — GitHub honors it there" {
  run gate "docs/CODEOWNERS"
  [ "$status" -eq 10 ]
}

@test "docs/CODEOWNERS mixed with an otherwise-exempt docs file is not exempt" {
  run gate "docs/guide.md" "docs/CODEOWNERS"
  [ "$status" -eq 10 ]
}

@test "a CODEOWNERS-named file GitHub ignores does not trip the carve-out" {
  run gate "internal/CODEOWNERS"
  [ "$status" -eq 10 ]
}

@test "CODEOWNERS-named file under an exempt tree GitHub ignores stays exempt" {
  run gate "site/src/content/docs/CODEOWNERS"
  [ "$status" -eq 0 ]
}

@test "mise.toml is never exempt" {
  run gate "mise.toml"
  [ "$status" -eq 10 ]
}

@test "scripts/foo.sh is never exempt" {
  run gate "scripts/foo.sh"
  [ "$status" -eq 10 ]
}

@test "a listed lockfile shape under scripts/ is exempt" {
  run gate "scripts/uv.lock"
  [ "$status" -eq 0 ]
}

@test "an unlisted lockfile under scripts/ is not exempt" {
  # Colloquially a lockfile, but not a listed DEPENDENCY_ONLY_PATHS shape.
  run gate "scripts/poetry.lock"
  [ "$status" -eq 10 ]
}

@test "paths containing spaces do not break parsing" {
  run gate "docs/a file with spaces.md"
  [ "$status" -eq 0 ]
}

@test "empty input fails closed" {
  run gate_empty
  [ "$status" -eq 1 ]
}

@test "missing policy fails closed" {
  run gate_with_root "$TMPDIR_FIX" "site/index.md"
  [ "$status" -eq 1 ]
}

@test "a mixed diff is not exempt and names the offending file" {
  run gate "site/index.md" "internal/foo.go"
  [ "$status" -eq 10 ]
  [[ "$output" == *"internal/foo.go"* ]]
}

@test "a scripts manifest can change the gate" {
  run gate "scripts/pyproject.toml"
  [ "$status" -eq 10 ]
}
