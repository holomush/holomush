<!-- SPDX-License-Identifier: Apache-2.0 -->

# HoloMUSH tooling review

## Task migration

The comparison uses commit `3fe08d0c`. Of 94 Taskfile entries, 89 keep their names under `mise run`. This includes scoped arguments after `--` and the workspace command that prints a path on standard output. The other five entries change as follows.

| Old entry | Decision |
| --- | --- |
| `pr-prep:fast:run` | `check` runs the shared steps. Use `pr-prep` for routing, locking and a result file. |
| `pr-prep:run` | `check:full` adds integration and browser tests. Use `pr-prep:full` for the same lock and report. |
| `lint:no-zensical` | Retire the search for references to an obsolete tool. Build the site and follow the links instead. |
| `release:notes:collect` | Use `change` for a Changie fragment and `release:preview` to read the pending batch. |
| `release:cut` | Review and merge the release PR. Only the approved squash commit can receive the tag. |

The local hooks inspect staged changes and the commit subject. They leave full validation to the gate. A malformed staged file failed even with an unstaged repair. Both versions survived the failure.

## Local evidence

| Go unit suite | Cases | Skipped | Covered statements | Time in test runner |
| --- | ---: | ---: | ---: | ---: |
| Base | 11,891 | 4 | 33,730 of 62,683 | 97.264 s |
| Migration | 11,707 | 3 | 33,734 of 62,683 | 84.207 s |

The base run failed in a scanner that read a directory as a file and in a character name case under Go 1.27.5. The migration removes the scanner and selects Go 1.26.12. Cache state and the toolchain differ, so these samples cannot isolate the effect of deleting tests.

The full local gate took 524 seconds. The documentation gate took 39 seconds. The revised landing page suite passed all eight cases with coverage. When a browser fixture blocked clicks, the login test failed because the page stayed at the root. Separate trials caught an orphan invariant, stale generated files and a broken site link.

## CI and release boundaries

One job selects the CI path. Mixed changes and empty input run the full suite. Documentation changes keep the invariant guard. The issue gate reads the base policy. Buf publishes only on main. Benchmarks, scheduled soak tests, script tests and site publication keep separate triggers.

The local snapshot produced four archives and eight inventories. Both Linux images ran as `holomush`. Keep the deprecated GoReleaser Docker sections until a replacement signs the same image references. The release rehearsal used local Git refs and substitute GitHub responses. It rejected a missing approval and a conflicting tag. A later commit on main did not move the tag target.

The published v0.13.0 signature identifies main. The new deployment policy requires the exact tag, so that release cannot pass the new gate. Test a new signed release before relying on this path for rollback.

## Evidence still needed

- Compare cold and warm Linux runner installs and required results with the local macOS run. Exercise the PR and main events on GitHub.
- Confirm App permissions, tag protection and approval rules before setting `RELEASE_APP_LOGIN`. Follow the [release guide](../../site/src/content/docs/contributing/how-to/releases.md).
- Provision the trusted sandbox SSH host key. The deployment rehearsal used substitutes for SSH and registry responses. No release, cloud write or deployment took place.
