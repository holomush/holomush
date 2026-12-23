#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors
#
# PreToolUse hook on Bash: when the command is `git push` or `gh pr create`
# and the branch diff touches the crypto or the access-control surface, it
# reminds the agent to run the domain reviewer first. It never blocks.
#
# The trigger is the diff, never the words of a prompt. Tests set
# DOMAIN_GATE_CHANGED_PATHS and DOMAIN_GATE_CONTENT_DIFF in place of git.

set -u

input="$(cat)"
command="$(jq -r '.tool_input.command // ""' <<<"$input" 2>/dev/null)" || exit 0

git_push='(^|[^\w-])git(\s+(-[Cc]\s+\S+|--?[\w-]+(=\S+)?))*\s+push([^\w-]|$)'
gh_pr_create='(^|[^\w-])gh(\s+(-R\s+\S+|--repo(=|\s+)\S+))*\s+pr\s+create([^\w-]|$)'
rg -q -e "$git_push" -e "$gh_pr_create" <<<"$command" || exit 0

if [ -n "${DOMAIN_GATE_CHANGED_PATHS+set}" ]; then
  changed_paths="$DOMAIN_GATE_CHANGED_PATHS"
  content_diff="${DOMAIN_GATE_CONTENT_DIFF:-}"
else
  # The command can name its own directory: `git -C <dir> push` or `cd <dir> && ...`.
  dir="$(rg -o -r '$1' 'git\s+-C\s+(\S+)' <<<"$command" | head -n 1)"
  [ -n "$dir" ] || dir="$(rg -o -r '$1' '^\s*cd\s+(\S+)\s*(&&|;)' <<<"$command" | head -n 1)"
  dir="${dir%[\"\']}"
  dir="${dir#[\"\']}"
  cwd="$(jq -r '.cwd // ""' <<<"$input" 2>/dev/null)"
  [ -n "$cwd" ] && [ -d "$cwd" ] || cwd="$PWD"
  case "$dir" in
    "" | /*) ;;
    *) dir="$cwd/$dir" ;;
  esac
  # Use the directory from the command only when it is a worktree of this
  # repository. Git must not run in a directory that the command chose freely.
  common_dir() { git -C "$1" rev-parse --path-format=absolute --git-common-dir 2>/dev/null; }
  project="${CLAUDE_PROJECT_DIR:-$cwd}"
  if [ -n "$dir" ] && [ -d "$dir" ] && [ -n "$(common_dir "$project")" ] &&
    [ "$(common_dir "$dir")" = "$(common_dir "$project")" ]; then
    cwd="$dir"
  fi
  safe_git() { git -C "$cwd" -c core.fsmonitor=false "$@" 2>/dev/null; }
  base="$(safe_git merge-base HEAD origin/main)" || exit 0
  changed_paths="$(safe_git diff --no-ext-diff --no-textconv --name-only "$base"...HEAD)" || exit 0
  # A migration or a plugin manifest is on the crypto surface by its content.
  content_diff="$(safe_git diff --no-ext-diff --no-textconv -U0 "$base"...HEAD -- \
    '*migrations/*.sql' 'plugins/*/plugin.yaml')" || content_diff=""
fi

crypto_paths='internal/eventbus/crypto/|internal/eventbus/codec/|internal/eventbus/history/dispatcher\.go|internal/eventbus/history/cold_postgres\.go|internal/plugin/event_emitter\.go|internal/eventbus/audit/projection\.go|migrations/.*crypto_keys|migrations/.*events_audit'
crypto_content='^[+-].*(crypto_keys|events_audit|crypto:|emits:|sensitivity:|event_type:)'
access_paths='(^|/)internal/access/'

message=""
if rg -q "$crypto_paths" <<<"$changed_paths" || rg -q "$crypto_content" <<<"$content_diff"; then
  message="This branch changes the event-payload crypto surface. Run the crypto-reviewer agent and get READY before this push or pull request, unless it ran on the current branch tip or the user said to skip it."
fi
if rg -q "$access_paths" <<<"$changed_paths"; then
  message="${message:+$message }This branch changes internal/access/. Run the abac-reviewer agent and get READY before this push or pull request, unless it ran on the current branch tip or the user said to skip it."
fi

[ -n "$message" ] || exit 0

jq -cn --arg msg "$message" \
  '{hookSpecificOutput: {hookEventName: "PreToolUse", additionalContext: $msg}}'
exit 0
