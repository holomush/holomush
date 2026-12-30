#!/usr/bin/env bats
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors

# Test selection of `mise-tasks/test/int/_default` and
# `scripts/integration-test-args.sh`. The task runs on a small module with no
# dependencies. A substitute for `gotestsum` passes the arguments to `go test`.

setup_file() {
  if [ ! -f "mise.toml" ]; then
    echo "ERROR: bats must be invoked from the repo root (try 'mise run test:bats')." >&2
    exit 1
  fi
}

setup() {
  TASK="$PWD/mise-tasks/test/int/_default"
  MODULE="$BATS_TEST_TMPDIR/a module"
  STUBS="$BATS_TEST_TMPDIR/stubs"
  mkdir -p "$STUBS" "$MODULE"/{mixed,tagged,unit,suite}
  ln -s "$PWD/scripts" "$MODULE/scripts"
  cat >"$STUBS/gotestsum" <<'STUB'
#!/usr/bin/env bash
while [ "$1" != "--" ]; do shift; done
shift
go test -v "$@"
STUB
  chmod +x "$STUBS/gotestsum"
  export PATH="$STUBS:$PATH"
  cd "$MODULE"
  printf 'module example.test/m\n\ngo 1.26\n' >go.mod
  test_file mixed/unit_test.go "" mixed TestUnit
  test_file mixed/int_test.go integration mixed TestInt TestIntOther
  test_file mixed/external_test.go integration mixed_test TestExternal
  test_file mixed/no_int_test.go '!integration' mixed TestNoInt
  test_file mixed/soak_test.go 'integration && soak' mixed TestSoak
  test_file tagged/int_test.go integration tagged TestTagged
  test_file unit/unit_test.go "" unit TestUnitOnly
}

# test_file <path> <build constraint> <package> <test name>...
test_file() {
  local path="$1" constraint="$2" package="$3" name
  shift 3
  {
    [ -z "$constraint" ] || printf '//go:build %s\n\n' "$constraint"
    printf 'package %s\n\nimport "testing"\n' "$package"
    for name in "$@"; do
      printf '\nfunc %s(t *testing.T) { t.Run("sub", func(*testing.T) {}) }\n' "$name"
    done
  } >"$path"
}

# ran <argument>... prints the names of the top-level tests that the task runs.
ran() {
  local output
  output="$("$TASK" "$@")" || return
  sed -nE 's/^=== RUN +([^/]+)$/\1/p' <<<"$output" | sort | tr '\n' ' '
}

@test "with no argument, each integration test runs and no unit test runs" {
  [ "$(ran)" = "TestExternal TestInt TestIntOther TestTagged " ]
}

@test "one package runs only the integration tests of that package" {
  [ "$(ran ./mixed)" = "TestExternal TestInt TestIntOther " ]
}

@test "a package with only tagged files can be named" {
  [ "$(ran ./tagged)" = "TestTagged " ]
}

@test "the subtests of a selected test run" {
  [[ "$("$TASK" ./tagged)" == *"--- PASS: TestTagged/sub"* ]]
}

@test "the task writes the coverage file" {
  "$TASK" ./tagged
  [ -s coverage-int.out ]
}

@test "a go test flag turns the selection off" {
  [ "$(ran -run 'TestUnit|TestInt$' ./mixed)" = "TestInt TestUnit " ]
}

@test "tagged examples and fuzz tests run" {
  cat >tagged/more_test.go <<'GO'
//go:build integration

package tagged

import (
	"fmt"
	"testing"
)

func ExampleTagged() {
	fmt.Println("out")
	// Output: out
}

func FuzzTagged(f *testing.F) {
	f.Add(1)
	f.Fuzz(func(*testing.T, int) {})
}
GO
  printf 'package tagged\n\nfunc Tagged() {}\n' >tagged/tagged.go
  [ "$(ran ./tagged)" = "ExampleTagged FuzzTagged TestTagged " ]
}

@test "an untagged file that starts a Ginkgo suite counts as an integration file" {
  cat >suite/suite_test.go <<'GO'
package suite

import "testing"

func RunSpecs(*testing.T, string) {}

func TestSuite(t *testing.T) { RunSpecs(t, "suite") }
GO
  printf '//go:build integration\n\npackage suite\n' >suite/spec_test.go
  test_file suite/unit_test.go "" suite TestSuiteUnit
  [ "$(ran ./suite)" = "TestSuite " ]
}

@test "a package whose tagged files give no test to select is an error" {
  test_file suite/runner_test.go "" suite TestCases
  printf '//go:build integration\n\npackage suite\n' >suite/cases_test.go
  run "$TASK"
  [ "$status" -ne 0 ]
  [[ "$output" == *"no test to select in: example.test/m/suite"* ]]
  [[ "$output" != *"=== RUN"* ]]
}

@test "a package with no integration test is an error" {
  run "$TASK" ./unit
  [ "$status" -ne 0 ]
  [[ "$output" == *"no integration tests in: ./unit"* ]]
  [[ "$output" != *"=== RUN"* ]]
}

@test "a package that does not exist is an error" {
  run "$TASK" ./absent
  [ "$status" -ne 0 ]
  [[ "$output" == *"/absent"* ]]
}

@test "a failure to build the filter is an error" {
  printf '#!/bin/sh\nexit 1\n' >"$STUBS/paste"
  chmod +x "$STUBS/paste"
  run "$TASK"
  [ "$status" -ne 0 ]
  [[ "$output" != *"=== RUN"* ]]
}
