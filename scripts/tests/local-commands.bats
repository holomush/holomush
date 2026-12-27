#!/usr/bin/env bats
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors

# Behavior cases for two local commands that other tools depend on:
# `mise run test -- <args>` passes its arguments to the test runner, and
# `mise run workspace:new -- <name>` prints only the worktree path on stdout.
# Each case runs the task file with a recording substitute on PATH, so no
# test suite runs and no tool is installed.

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
  mkdir -p "$STUBS"
  # Keep the caller's Git configuration and hook environment out of the
  # repositories that the cases build.
  export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
  unset GIT_DIR GIT_INDEX_FILE GIT_WORK_TREE
}

stub() {
  printf '#!/usr/bin/env bash\n%s\n' "$2" >"$STUBS/$1"
  chmod +x "$STUBS/$1"
}

@test "test passes scoped arguments to the test runner" {
  stub gotestsum 'printf "%s\n" "$@" >"$RECORD"'
  RECORD="$TMP/args" PATH="$STUBS:$PATH" run bash mise-tasks/test/_default -run TestName ./internal/command/
  [ "$status" -eq 0 ]
  printf '%s\n' --format pkgname -- -race -count=1 -run TestName ./internal/command/ >"$TMP/want"
  diff "$TMP/want" "$TMP/args"
}

@test "test runs every package when it gets no arguments" {
  stub gotestsum 'printf "%s\n" "$@" >"$RECORD"'
  RECORD="$TMP/args" PATH="$STUBS:$PATH" run bash mise-tasks/test/_default
  [ "$status" -eq 0 ]
  printf '%s\n' --format pkgname -- -race -count=1 ./... >"$TMP/want"
  diff "$TMP/want" "$TMP/args"
}

@test "test fails when the test runner fails" {
  stub gotestsum 'exit 3'
  PATH="$STUBS:$PATH" run bash mise-tasks/test/_default ./internal/command/
  [ "$status" -eq 3 ]
}

# Builds a primary checkout with an `origin` that has `main`, and copies in
# the task and its helper.
primary() {
  git init -q --bare -b main "$TMP/origin.git"
  git init -q -b main "$TMP/primary"
  cd "$TMP/primary"
  git config user.name Test
  git config user.email test@example.com
  mkdir -p scripts mise-tasks/workspace
  cp "$REPO/scripts/git-main-repo.sh" scripts/
  cp "$REPO/mise-tasks/workspace/new" mise-tasks/workspace/
  git add -A
  git commit -qm base
  git remote add origin "$TMP/origin.git"
  git push -q origin main
  stub mise 'echo "mise $*"'
}

@test "workspace:new prints only the worktree path on stdout" {
  primary
  PATH="$STUBS:$PATH" run --separate-stderr bash mise-tasks/workspace/new feature-one
  [ "$status" -eq 0 ]
  [ "$output" = "$TMP/.worktrees/feature-one" ]
  [ "$(git -C "$TMP/.worktrees/feature-one" branch --show-current)" = "feature-one" ]
}

@test "workspace:new reopens an existing worktree" {
  primary
  PATH="$STUBS:$PATH" bash mise-tasks/workspace/new feature-one 2>/dev/null
  git -C "$TMP/.worktrees/feature-one" commit -q --allow-empty -m work
  work="$(git rev-parse feature-one)"
  PATH="$STUBS:$PATH" run --separate-stderr bash mise-tasks/workspace/new feature-one
  [ "$status" -eq 0 ]
  [ "$output" = "$TMP/.worktrees/feature-one" ]
  [ "$(git worktree list | wc -l)" -eq 2 ]
  [ "$(git rev-parse feature-one)" = "$work" ]
  [ "$work" != "$(git rev-parse main)" ]
}

@test "workspace:new checks out a branch that exists" {
  primary
  git branch feature-two
  git commit -q --allow-empty -m later
  PATH="$STUBS:$PATH" run --separate-stderr bash mise-tasks/workspace/new feature-two
  [ "$status" -eq 0 ]
  [ "$(git -C "$TMP/.worktrees/feature-two" rev-parse HEAD)" = "$(git rev-parse feature-two)" ]
  [ "$(git rev-parse feature-two)" != "$(git rev-parse main)" ]
}

@test "workspace:new refuses a name that leaves the worktree directory" {
  primary
  for name in ../escape a/b -x "" . .. a..b; do
    PATH="$STUBS:$PATH" run --separate-stderr bash mise-tasks/workspace/new "$name"
    [ "$status" -eq 1 ] || { echo "name '$name' gave status $status" >&2; return 1; }
    [ -z "$output" ]
  done
  [ ! -e "$TMP/.worktrees" ]
}

@test "workspace:new fails when tool installation fails" {
  primary
  stub mise 'exit 7'
  PATH="$STUBS:$PATH" run --separate-stderr bash mise-tasks/workspace/new feature-one
  [ "$status" -ne 0 ]
  [ -z "$output" ]
}
