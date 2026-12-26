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

## What still catches regressions

| Area | Removed assertion | Remaining evidence |
| --- | --- | --- |
| Access, event history, stores and telemetry | A design document contains required words or citations | Seed-policy tests exercise authorization. Event delivery, store migrations and instrumentation have Go tests. |
| Invariants, world SQL, names and session routing | A named test, helper, count or coverage matrix exists | Invariant ownership and bindings still resolve. Architecture guards inspect production code. Integration cases execute the routes. |
| Release, Taskfile and CI | Upstream tools accept sample inputs, or a file contains a command | Exercise scoped arguments, workflow routing, failure propagation, artifact completeness and the reviewed release tree. |
| Rekey harness | Six cases inspect fixture counts and accessors | Thirteen rekey test files call the same fixture. The abort case checks the checkpoint and audit event. |
| Web and site | Source strings or fixed marketing copy match expectations | Component tests render the UI. Playwright compares cards with database rows and follows navigation. The site build and link crawl catch broken routes. |
| Plugin, agent and script tooling | Retired tool names or example wording occur in a file | Keep manifest validation, hook exit behavior and the Python and Bats cases that run project commands. |

## CI and release boundaries

The previous release job accepted any nonempty archive set. With only the Linux amd64 archive, it missed absent Linux arm64, Darwin amd64 and Darwin arm64 archives. It verified the signature on the checksum list without downloading the archives. Neither declared source inventory (SPDX or CycloneDX) appeared in the published assets. The snapshot now requires both formats for each archive.

One job selects the CI path. Mixed changes and empty input run the full suite. Documentation changes keep the invariant guard. The issue gate reads the base policy. Buf publishes only on main. Benchmarks, scheduled soak tests, script tests and site publication keep separate triggers.

The local snapshot produced four archives and eight inventories. Both Linux images ran as `holomush`. Keep the deprecated GoReleaser Docker sections until a replacement signs the same image references. The release rehearsal used local Git refs and substitute GitHub responses. It rejected a missing approval and a conflicting tag. A later commit on main did not move the tag target.

The published v0.13.0 signature identifies main. The new deployment policy requires the exact tag, so that release cannot pass the new gate. Test a new signed release before relying on this path for rollback.

## Tests added after the migration

A later audit compared the open tasks of the three OpenSpec changes with the repository. It found behavior that the migration exercised by hand and left without a test. These tests now cover it:

- `scripts/tests/test_release.py` builds a disposable repository with this repository's Changie configuration. The release check accepts the generated release and rejects the same release with one unrelated file. A release with no notes fails. A feature note raises a pending fix release to a minor version and keeps both notes. The release identity rejects another author, base branch, head branch or a deleted head repository, and a login that is not an App.
- `scripts/tests/local-commands.bats` runs `mise-tasks/test/_default` and `mise-tasks/workspace/new` with recording substitutes. The test command passes scoped arguments to the runner and returns its status. The workspace command prints only the worktree path on standard output, reopens a worktree, checks out a branch that exists and refuses a name outside the worktree directory.

The audit also found that the nightly quarantine job hid a failed E2E image build, because the build ran inside a step that is allowed to fail. The image now builds in a step of its own. Compose startup and the coverage check stay inside that step. The acceptance command of `adopt-mise-and-hk` named Go Task, which the migration removed. It now names `mise run pr-prep`.

## Release and deployment rehearsals

These tests run the real scripts and the real workflow steps. A substitute answers each call to GitHub, the cloud provider and SSH from local state, and records the call. A workflow step runs with `bash -e`, as the runner runs it, and on a search path that holds only the substitutes and a list of local programs. Nothing reaches a network.

- `scripts/tests/test_release_pr.py` runs `scripts/release-pr.sh` and the approval step of `release.yaml` in a disposable repository. Without notes, no release PR is proposed, and a pending one is closed. A feature that follows a fix updates the same PR to a minor release with both notes. A run for an older main commit does nothing. A second release PR, or one from another author, stops the run. The tag names the release merge after main advances. No tag is planned without one merged release PR from the App that a member approved at its final revision. While the tagged release has no successful publication run, the next batch waits. A tag on another commit stops the run. Publication refuses a version that has a release, a tag name that differs from the reviewed version, and a tag on an ordinary commit.
- `scripts/tests/test_deploy_workflows.py` runs every step of the bootstrap job with the dry-run input, in order, with each lookup finding nothing. The steps made eight read calls and no call that writes. Without the pinned host key, bootstrap and deploy stop before any SSH call, and deploy writes exactly the address and the key of the secret to the known hosts file. Every `ssh` call in both workflows requires strict host key checking, and both workflows install one `doctl` version.
- Each of these tests failed when its guard was removed: 13 changes on the release side, and 19 on the deployment side, among them each of the 14 dry-run guards.

One rehearsal is a record and not a test. An OpenSSH 10.6 client connected to a local server on the loopback address with the options of the deploy workflow. With the key of another host in the known hosts file, and with no key in it, the client stopped with `Host key verification failed`, exit status 255, and the remote command did not run. With the right key the command ran.

The nightly quarantine job now sets `HOLOMUSH_RUN_QUARANTINED` on its E2E step, and `compose.e2e.yaml` passes it to the Playwright container. With a tagged probe spec, Playwright listed no test without the variable and one test with it. The changed job did not run on GitHub yet.

## Evidence still needed

- The effective tool versions on a clean machine and in CI, the repeated installation and an independent Vuln result have no record.

- Compare cold and warm Linux runner installs and required results with the local macOS run. Exercise the PR and main events on GitHub.
- The release rehearsals use substitute GitHub responses. They do not show that the installed App holds the permissions, that a tag rule lets it create the tag, or that a push of the release branch after a workflow file changed on main succeeds without the Workflows permission.
- Confirm App permissions, tag protection and approval rules before setting `RELEASE_APP_LOGIN`. Follow the [release guide](../../site/src/content/docs/contributing/how-to/releases.md).
- Provision the trusted sandbox SSH host key. The deployment rehearsal used substitutes for SSH and registry responses. No release, cloud write or deployment took place.
