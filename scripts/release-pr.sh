#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors
set -euo pipefail
repo=holomush/holomush
branch=automation/release
case "$1" in
  plan)
    [[ "$RELEASE_APP_LOGIN" == *"[bot]" ]]
    tag=$(changie latest)
    [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]
    if [[ "$tag" != v0.13.0 ]]; then
      # Recover the exact merge even when another main push queued first.
      merge=$(git log -1 --format=%H --first-parent --diff-filter=A -- ".changes/$tag.md")
      [[ $(python3 scripts/release.py reviewed "$merge") == "$tag" ]]
      if ! git show-ref --verify --quiet "refs/tags/$tag"; then
        printf 'operation=tag\ntag=%s\n' "$tag" >> "$GITHUB_OUTPUT"
        exit 0
      fi
      [[ $(git rev-parse "refs/tags/$tag") == "$merge" ]]
      runs=$(gh run list -R "$repo" -w release.yaml --event push --commit "$merge" --status success --json headBranch)
      jq -e --arg tag "$tag" 'any(.[]; .headBranch == $tag)' <<< "$runs" >/dev/null || {
        echo "Waiting for verified publication of $tag"
        exit 0
      }
    fi
    [[ $(gh release view -R "$repo" --json tagName -q .tagName) == "$tag" ]]
    [[ $(gh api "repos/$repo/commits/main" --jq .sha) == "$GITHUB_SHA" ]] || exit 0
    prs=$(gh api "repos/$repo/pulls?state=open&head=holomush:$branch&base=main")
    jq -e --arg bot "$RELEASE_APP_LOGIN" 'length <= 1 and all(.[]; .user.login == $bot)' <<< "$prs" >/dev/null
    pr=$(jq -r '.[0].number // empty' <<< "$prs")
    echo "pr=$pr" >> "$GITHUB_OUTPUT"
    if ! compgen -G '.changes/unreleased/*.yaml' >/dev/null; then
      if [[ -n "$pr" ]]; then echo operation=close >> "$GITHUB_OUTPUT"; fi
      exit 0
    fi
    python3 scripts/release.py fragments
    changie batch auto --allow-no-changes=false
    changie merge
    printf 'operation=propose\ntag=%s\n' "$(changie latest)" >> "$GITHUB_OUTPUT"
    ;;
  tag)
    merge=$(git log -1 --format=%H --first-parent --diff-filter=A -- ".changes/$TAG.md")
    git push origin "$merge:refs/tags/$TAG"
    ;;
  close)
    gh pr close "$PR" -R "$repo"
    ;;
  propose)
    git config user.name "$RELEASE_APP_LOGIN"
    git config user.email "${RELEASE_APP_LOGIN}@users.noreply.github.com"
    title="chore(release): prepare $TAG"
    git add -A -- .changes CHANGELOG.md
    git commit -m "$title"
    git push --force-with-lease origin "HEAD:refs/heads/$branch"
    if [[ -z "$PR" ]]; then
      gh pr create -R "$repo" --head "$branch" --base main --title "$title" --body-file ".changes/$TAG.md"
    else
      gh pr edit "$PR" -R "$repo" --title "$title" --body-file ".changes/$TAG.md"
    fi
    ;;
  *) exit 2 ;;
esac
