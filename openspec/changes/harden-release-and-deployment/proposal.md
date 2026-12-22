# Proposal

## Why

Release notes now start with commit subjects and need a separate editorial pass after publication. A short note reviewed with each change can explain its effect on players, operators and plugin authors while the author still has the context.

## What Changes

- **BREAKING** Replace manual release dispatch and Cocogitto version bumps with one reviewed Changie release PR. Its merge authorizes a tag at the merge commit. Deployment stays manual.
- Collect fragments for changes people need to know about. Use them to choose the version and produce the changelog, GitHub release notes and site history.
- Retire the commit-based notes, release increment parser and Claude-specific collection and publication scripts. Keep conventional commit and PR title validation independent of versioning.
- Share build inputs across snapshots and releases. Require the complete archive set, signatures and provenance for the tagged revision.
- Validate the release and image before deployment. Keep infrastructure bootstrap separate.

## Capabilities

### New Capabilities

- `release-integrity` covers fragment review, release preparation, tagging, publication, verification and deployment.

### Modified Capabilities

## Impact

Follows `replace-go-task-with-mise`. Covers the release tooling in [#5145](https://github.com/holomush/holomush/issues/5145) and [#4672](https://github.com/holomush/holomush/issues/4672). Supersede the conflicting release decisions and update contributor and operator guidance in the same change.

Run `mise run release:check && mise run release:snapshot` without publishing credentials. Rehearse the release PR, tag and retry scenarios in a disposable repository. No live release, tag push or deployment is part of this rehearsal.
