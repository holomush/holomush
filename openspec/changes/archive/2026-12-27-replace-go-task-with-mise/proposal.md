# Proposal

## Why

The task runner also stores path policy and coordinates release, generation and CI. The two CI workflows can post opposite results for the same change.

## What Changes

- **BREAKING** Replace `task` with native `mise run` commands. Consolidate duplicate work and remove obsolete commands, installers, fixtures and dependencies.
- Route local and hosted checks from one path policy. Keep all required names and give each a single result.
- Update scripts, worktree creation, agent rules, GoReleaser hooks and live documentation in the same cutover.

## Capabilities

### New Capabilities

- `developer-commands` covers the public commands and their observable results.

### Modified Capabilities

- `ci-docs-only-routing` replaces overlapping triggers with one routing decision.
- `invariant-registry` moves the docs guard to the mise entry point.

## Impact

Follow `adopt-mise-and-hk` and `trim-redundant-tests`. Addresses [#4931](https://github.com/holomush/holomush/issues/4931), [#5151](https://github.com/holomush/holomush/issues/5151) and the duplicate results in [#4677](https://github.com/holomush/holomush/issues/4677). With Go Task absent, run `mise run check && mise run pr-prep:full` on a code diff. Exercise the routing matrix separately.
