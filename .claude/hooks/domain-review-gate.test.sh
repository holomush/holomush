#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors
#
# Test harness for domain-review-gate.sh. It feeds synthetic PreToolUse JSON
# on stdin and sets the changed paths through DOMAIN_GATE_CHANGED_PATHS.

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
HOOK="$SCRIPT_DIR/domain-review-gate.sh"

pass=0
fail=0

# expect_case <name> <command> <changed paths> <pattern the output must match, or empty for no output>
expect_case() {
  local name="$1" command="$2" paths="$3" want="$4" got status
  got="$(jq -cn --arg cmd "$command" '{tool_input:{command:$cmd}}' |
    DOMAIN_GATE_CHANGED_PATHS="$paths" DOMAIN_GATE_CONTENT_DIFF="${DOMAIN_GATE_CONTENT_DIFF:-}" "$HOOK" 2>&1)"
  status=$?
  if [ "$status" -ne 0 ]; then
    echo "FAIL $name: exit $status" >&2; fail=$((fail+1)); return
  fi
  if [ -z "$want" ]; then
    [ -z "$got" ] || { echo "FAIL $name: output not empty: $got" >&2; fail=$((fail+1)); return; }
  else
    grep -qE "$want" <<<"$got" || { echo "FAIL $name: '$got' !~ /$want/" >&2; fail=$((fail+1)); return; }
  fi
  pass=$((pass+1))
}

CRYPTO='internal/eventbus/crypto/aad/aad.go'
ACCESS='internal/access/policy/engine.go'
OTHER='internal/world/service.go'

expect_case "push-crypto" 'git push -u origin feat' "$CRYPTO" 'crypto-reviewer'
expect_case "push-access" 'git push' "$ACCESS" 'abac-reviewer'
expect_case "pr-create-access" 'gh pr create -R holomush/holomush --title x' "$ACCESS" 'abac-reviewer'
expect_case "chained-push" 'git add -A && git push' "$CRYPTO" 'crypto-reviewer'
expect_case "both-surfaces" 'git push' "$CRYPTO"$'\n'"$ACCESS" 'crypto-reviewer.*abac-reviewer'
expect_case "migration-on-crypto-keys" 'git push' 'internal/store/migrations/000041_crypto_keys_index.sql' 'crypto-reviewer'
expect_case "context-json-shape" 'git push' "$ACCESS" '"hookEventName":"PreToolUse".*"additionalContext"'

expect_case "push-other-paths" 'git push' "$OTHER" ''
expect_case "push-no-changes" 'git push' '' ''
expect_case "access-lookalike-path" 'git push' 'docs/internal/accessibility.md' ''
expect_case "git-dash-c-push" 'git -C /x/y push' "$ACCESS" 'abac-reviewer'
expect_case "git-config-push" 'git -c a=b --no-pager push origin feat' "$ACCESS" 'abac-reviewer'
expect_case "push-then-semicolon" 'git push; echo done' "$ACCESS" 'abac-reviewer'
expect_case "push-in-subshell" '(git push)' "$ACCESS" 'abac-reviewer'
expect_case "gh-repo-flag-first" 'gh -R holomush/holomush pr create --title x' "$ACCESS" 'abac-reviewer'
# One environment string holds at most 128 KiB on Linux, so the list stays under it.
expect_case "surface-first-of-many-paths" 'git push' "$ACCESS"$'\n'"$(seq 1 8000 | sed 's|^|docs/f|')" 'abac-reviewer'
DOMAIN_GATE_CONTENT_DIFF='+ALTER TABLE events_audit ALTER COLUMN ts TYPE BIGINT;' \
  expect_case "migration-content-on-events-audit" 'git push' 'internal/store/migrations/000038_timestamps_to_bigint.sql' 'crypto-reviewer'
DOMAIN_GATE_CONTENT_DIFF='+  emits:' \
  expect_case "manifest-crypto-emits" 'git push' 'plugins/core-scenes/plugin.yaml' 'crypto-reviewer'
DOMAIN_GATE_CONTENT_DIFF=$'-      sensitivity: always\n+      sensitivity: never' \
  expect_case "manifest-sensitivity-change" 'git push' 'plugins/core-scenes/plugin.yaml' 'crypto-reviewer'
DOMAIN_GATE_CONTENT_DIFF='+description: a scene plugin' \
  expect_case "manifest-other-change" 'git push' 'plugins/core-scenes/plugin.yaml' ''

expect_case "not-a-push" 'git status' "$ACCESS" ''
expect_case "stash-push-is-not-push" 'git stash push -m wip' "$ACCESS" ''
expect_case "pr-view" 'gh pr view 12 --json state' "$ACCESS" ''
expect_case "pushd-is-not-push" 'pushd internal/access' "$ACCESS" ''

echo "pass=$pass fail=$fail"
[ "$fail" -eq 0 ]
