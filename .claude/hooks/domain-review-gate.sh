#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors
#
# PreToolUse hook on Bash: when the command is `git push` or `gh pr create`
# and the branch diff touches the crypto or the access-control surface, it
# reminds the agent to run the domain reviewer first. It never blocks.
#
# The trigger is the diff, never the words of a prompt.
# DOMAIN_GATE_CHANGED_PATHS replaces the git lookup in tests.

set -uo pipefail

input="$(cat)"
command="$(printf '%s' "$input" | jq -r '.tool_input.command // ""' 2>/dev/null)" || exit 0

if ! printf '%s' "$command" | rg -q '(^|[;&|[:space:]])(git[[:space:]]+push|gh[[:space:]]+pr[[:space:]]+create)([[:space:]]|$)'; then
  exit 0
fi

if [ -n "${DOMAIN_GATE_CHANGED_PATHS+set}" ]; then
  changed_paths="$DOMAIN_GATE_CHANGED_PATHS"
else
  cwd="$(printf '%s' "$input" | jq -r '.cwd // ""' 2>/dev/null)"
  [ -n "$cwd" ] && [ -d "$cwd" ] || cwd="$PWD"
  base="$(git -C "$cwd" merge-base HEAD origin/main 2>/dev/null)" || exit 0
  changed_paths="$(git -C "$cwd" diff --name-only "$base"...HEAD 2>/dev/null)" || exit 0
fi

crypto_paths='internal/eventbus/crypto/|internal/eventbus/codec/|internal/eventbus/history/dispatcher\.go|internal/eventbus/history/cold_postgres\.go|internal/plugin/event_emitter\.go|internal/eventbus/audit/projection\.go|migrations/.*crypto_keys|migrations/.*events_audit'
access_paths='(^|/)internal/access/'

message=""
if printf '%s' "$changed_paths" | rg -q "$crypto_paths"; then
  message="This branch changes the event-payload crypto surface. Run the crypto-reviewer agent and get READY before this push or pull request, unless it ran on the current branch tip or the user said to skip it."
fi
if printf '%s' "$changed_paths" | rg -q "$access_paths"; then
  message="${message:+$message }This branch changes internal/access/. Run the abac-reviewer agent and get READY before this push or pull request, unless it ran on the current branch tip or the user said to skip it."
fi

[ -n "$message" ] || exit 0

jq -cn --arg msg "$message" \
  '{hookSpecificOutput: {hookEventName: "PreToolUse", additionalContext: $msg}}'
