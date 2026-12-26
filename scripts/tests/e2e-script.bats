#!/usr/bin/env bats
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors

# Behavior cases for scripts/e2e.sh, which `mise run test:e2e` and
# `mise run test:e2e:cover` call. Each case runs the script in an empty
# directory with recording substitutes for `docker` and `go` on PATH, so no
# container starts and no browser runs.

bats_require_minimum_version 1.5.0

setup_file() {
  if [ ! -f "mise.toml" ]; then
    echo "ERROR: bats must be invoked from the repo root (try 'mise run test:bats')." >&2
    exit 1
  fi
}

setup() {
  REPO="$PWD"
  TMP="$(cd "$BATS_TEST_TMPDIR" && pwd -P)"
  STUBS="$TMP/stubs"
  export CALLS="$TMP/calls"
  mkdir -p "$STUBS" "$TMP/work/scripts"
  cp "$REPO/scripts/e2e.sh" "$REPO/scripts/e2e-summary.sh" "$TMP/work/scripts/"
  : >"$CALLS"
  cat >"$STUBS/docker" <<'STUB'
#!/usr/bin/env bash
echo "docker $*" >>"$CALLS"
case "$*" in
  *" ps -aq") printf '%s' "${EXISTING:-}" ;;
  *" run --rm playwright "*) exit "${BROWSER_STATUS:-0}" ;;
esac
STUB
  cat >"$STUBS/go" <<'STUB'
#!/usr/bin/env bash
echo "go $*" >>"$CALLS"
[ "${CONVERT_STATUS:-0}" -eq 0 ] || exit "$CONVERT_STATUS"
printf 'mode: atomic\nexample.com/a.go:1.1,2.2 1 %s\n' "${COVERED:-1}" >coverage-e2e.out
STUB
  chmod +x "$STUBS/docker" "$STUBS/go"
  cd "$TMP/work"
}

@test "a passing coverage run keeps the profile and removes the raw data" {
  PATH="$STUBS:$PATH" COVER=1 run bash scripts/e2e.sh --grep smoke
  [ "$status" -eq 0 ]
  [[ "$(<"$CALLS")" == *" run --rm playwright npx playwright test --grep smoke"* ]]
  [[ "$(<"$CALLS")" == *"-f compose.e2e.cover.yaml down -v"* ]]
  [ -f coverage-e2e.out ]
  [ ! -e .coverdata ]
}

@test "a failed coverage conversion fails the run and still cleans up" {
  export CONVERT_STATUS=4
  PATH="$STUBS:$PATH" COVER=1 run bash scripts/e2e.sh
  [ "$status" -eq 4 ]
  [[ "$(<"$CALLS")" == *" down -v"* ]]
  [ ! -e .coverdata ]
}

@test "a coverage profile with no covered statement fails the run" {
  export COVERED=0
  PATH="$STUBS:$PATH" COVER=1 run bash scripts/e2e.sh
  [ "$status" -eq 1 ]
  [[ "$output" == *"No E2E statements covered"* ]]
  [[ "$(<"$CALLS")" == *" down -v"* ]]
  [ ! -e .coverdata ]
}

@test "a failed browser test keeps its exit status after cleanup" {
  export BROWSER_STATUS=7
  PATH="$STUBS:$PATH" run bash scripts/e2e.sh
  [ "$status" -eq 7 ]
  [[ "$(<"$CALLS")" == *" down -v"* ]]
  [[ "$(<"$CALLS")" != *"go tool"* ]]
}

@test "a failed browser test still fails a coverage run that converts" {
  export BROWSER_STATUS=7
  PATH="$STUBS:$PATH" COVER=1 run bash scripts/e2e.sh
  [ "$status" -eq 7 ]
  [ -f coverage-e2e.out ]
}

@test "an existing project stops the run and keeps its containers" {
  export EXISTING=abc123
  PATH="$STUBS:$PATH" run bash scripts/e2e.sh
  [ "$status" -eq 1 ]
  [[ "$output" == *"Stop the existing holomush-e2e project first."* ]]
  [[ "$(<"$CALLS")" != *" down -v"* ]]
  [[ "$(<"$CALLS")" != *" run --rm "* ]]
}
