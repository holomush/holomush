#!/usr/bin/env bats
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors

# Test selection of `scripts/integration-test-args.sh`. Each case runs the
# script, and then `go test`, on a small module with no dependencies.

setup_file() {
  if [ ! -f "mise.toml" ]; then
    echo "ERROR: bats must be invoked from the repo root (try 'mise run test:bats')." >&2
    exit 1
  fi
}

setup() {
  SCRIPT="$PWD/scripts/integration-test-args.sh"
  MODULE="$BATS_TEST_TMPDIR/a module"
  mkdir -p "$MODULE"/{mixed,tagged,unit,suite}
  cd "$MODULE"
  printf 'module example.test/m\n\ngo 1.26\n' >go.mod
  test_file mixed/unit_test.go "" TestUnit
  test_file mixed/int_test.go integration TestInt TestIntOther
  test_file mixed/no_int_test.go '!integration' TestNoInt
  test_file mixed/soak_test.go 'integration && soak' TestSoak
  test_file tagged/int_test.go integration TestTagged
  test_file unit/unit_test.go "" TestUnitOnly
}

# test_file <path> <build constraint> <test name>...
test_file() {
  local path="$1" constraint="$2" name
  shift 2
  {
    [ -z "$constraint" ] || printf '//go:build %s\n\n' "$constraint"
    printf 'package %s\n\nimport "testing"\n' "$(dirname "$path")"
    for name in "$@"; do
      printf '\nfunc %s(t *testing.T) { t.Run("sub", func(*testing.T) {}) }\n' "$name"
    done
  } >"$path"
}

# events <package>... prints the `go test -v` output of the selected arguments.
events() {
  local args=() arg selected
  selected="$("$SCRIPT" "$@")" || return
  while IFS= read -r arg; do args+=("$arg"); done <<<"$selected"
  go test -tags=integration -count=1 -v "${args[@]}"
}

# ran <package>... prints the names of the top-level tests that run.
ran() {
  local output
  output="$(events "$@")" || return
  sed -nE 's/^=== RUN +([^/]+)$/\1/p' <<<"$output" | sort | tr '\n' ' '
}

@test "each integration test runs and no unit test runs" {
  [ "$(ran ./...)" = "TestInt TestIntOther TestTagged " ]
}

@test "one package runs only the integration tests of that package" {
  [ "$(ran ./mixed)" = "TestInt TestIntOther " ]
}

@test "a package with only tagged files can be named" {
  [ "$(ran ./tagged)" = "TestTagged " ]
}

@test "the subtests of a selected test run" {
  [[ "$(events ./tagged)" == *"--- PASS: TestTagged/sub"* ]]
}

@test "an untagged file that starts a Ginkgo suite counts as an integration file" {
  cat >suite/suite_test.go <<'GO'
package suite

import "testing"

func RunSpecs(*testing.T, string) {}

func TestSuite(t *testing.T) { RunSpecs(t, "suite") }
GO
  printf '//go:build integration\n\npackage suite\n' >suite/spec_test.go
  test_file suite/unit_test.go "" TestSuiteUnit
  [ "$(ran ./suite)" = "TestSuite " ]
}

@test "a package with no integration test is an error" {
  run "$SCRIPT" ./unit
  [ "$status" -ne 0 ]
  [[ "$output" == *"no integration tests in: ./unit"* ]]
}

@test "a package that does not exist is an error" {
  run "$SCRIPT" ./absent
  [ "$status" -ne 0 ]
  [[ "$output" == *"/absent"* ]]
}
