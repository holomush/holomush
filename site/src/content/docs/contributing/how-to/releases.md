---
title: Prepare a release
---

## Write a note

When a change affects players, operators or plugin authors, run `mise run change`. Describe one observable effect and any action the reader must take. Commit the new fragment with the change. For a noninteractive example, run `mise run change -- -k Fixes -b "Closing a session now stops its event stream."`

| Kind | When to use it | Version change |
| --- | --- | --- |
| Breaking | An incompatible change, including an incompatible fix | Minor before 1.0, major after that |
| Features | A new capability | Minor |
| Fixes | A correction to existing behavior | Patch |
| Performance | A change in speed or resource use | Patch |
| Security | A disclosed security fix | Patch |
| Dependencies | An upgrade with a user-visible effect | Patch |

Routine dependency updates, tests and documentation need no note. Changes to deployment workflows, packaging and production images also need a note. For internal changes to product code or operations, explain `No release impact: <reason>` in the PR body. Reviewers must reject this exception if users need to know about the change.

Run `mise run release:preview`. Changie chooses the largest version change. Before the first stable release, change the Breaking rule to major and review the explicit 1.0 transition separately.

## Review and publish

The repository App needs Contents and Pull requests write access and permission to create release tags. Configure `RELEASE_APP_ID` and `RELEASE_APP_PRIVATE_KEY`. Set `RELEASE_APP_LOGIN` to its exact login including `[bot]` only after the seed matches the latest published tag and branch rules require current CI and human review.

Main updates and successful publications refresh one PR on `automation/release`. Correct mistakes in source fragments on main. The App regenerates the version file and changelog. Review the final revision, then squash merge it. The workflow compares the complete Git tree with a fresh Changie batch and tags only the approved commit. The tag triggers signing, publication and verification. Deployment needs separate approval.

## Rehearse and recover

Run `mise run release:check` and `mise run release:snapshot`. The snapshot builds the client, Linux plugins, four archives and two inventories per archive. It skips image publication and signing.

If a tag points to a different commit, stop and investigate. If the release already exists, rerun only failed attestation or verification jobs. Do not move a tag or publish a second copy. If publication stopped halfway, inspect the existing assets and image before recovery. A successful release run must exist before another batch. Use the Prepare release dispatch on main to resume after recovery.

See [release verification](/operating/how-to/deploy/verifying-releases/) for commands and sandbox safeguards.
