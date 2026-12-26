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

These tests run the real scripts and the real workflow steps. A substitute answers each call to GitHub, the cloud provider and SSH from local state, and records the call. A workflow step runs with `bash -e`, as the runner runs it. The search path holds only the substitutes and a list of local programs, so a call to another program by name fails. The GitHub substitute applies the filters of each call, so a call that loses a filter gets the wider answer that GitHub gives. The release tests push to a local bare repository. Nothing reaches a network.

- `scripts/tests/test_release_pr.py` runs `scripts/release-pr.sh` and the approval step of `release.yaml` in a disposable repository.
  - Without notes, the plan proposes no release, and the close operation closes a pending PR. A note of an unknown kind stops the plan.
  - The propose operation pushes a commit by the App whose tree equals the regenerated candidate, and opens one PR. After a feature follows the fix, it pushes the minor release with both notes and edits the same PR. It does not overwrite a release branch that moved after the checkout.
  - A run for an older main commit does nothing. A second release PR, or one from another author, stops the run. An open PR of another branch does not.
  - The tag names the release merge after main advances. No tag is planned unless one merged release PR from the App has the approval of a member, at its final revision, that was not withdrawn. A bot approval, an approval of another PR, an unmerged PR and a merge with two parents are refused.
  - While the tagged release has no successful push run of `release.yaml` for its tag, the next batch waits. A tag on another commit stops the run.
  - Publication refuses a version that has a release, a tag name that differs from the reviewed version, and a tag on an ordinary commit. Only a manual dispatch starts `deploy.yaml`, and the release workflows do not name it.
- `scripts/tests/test_deploy_workflows.py` runs every step of the bootstrap job with the dry-run input, in order, two times: with each lookup finding nothing, and with each lookup finding its resource. The steps made lookups and no call that writes. Without the pinned host key, bootstrap and deploy stop before any SSH call, and deploy writes exactly the address and the key of the secret to the known hosts file. Every line that calls `ssh` or `scp` in both workflows requires strict host key checking, and both workflows install one `doctl` version.
- Each guard was removed in turn, and a test failed each time: 30 changes on the release side and 22 on the deployment side, among them each of the 14 dry-run guards of the empty case.
- No test covers these: the digest and commit arguments of the deploy step, a bootstrap run without the dry-run input, and the comparison of `changie latest` with the reviewed version in `release.yaml`.

One rehearsal is a record and not a test. An OpenSSH 10.6 client connected to a local server on the loopback address with the options of the deploy workflow. With the key of another host in the known hosts file, and with no key in it, the client stopped with `Host key verification failed`, exit status 255, and the remote command did not run. With the right key the command ran.

The nightly quarantine job now sets `HOLOMUSH_RUN_QUARANTINED` on its E2E step, and `compose.e2e.yaml` passes it to the Playwright container. A local run of the job's command, `mise run --skip-deps test:e2e:cover -- --grep @quarantine`, with a temporary tagged spec gave `No tests found` without the variable. With the variable, the spec ran and passed. The changed job did not run on GitHub yet. Its E2E step is allowed to fail, so a run that selects no spec still passes. No spec carries the tag today.

## Evidence still needed

- The effective tool versions on a clean machine and in CI, the repeated installation and an independent Vuln result have no record.

- Compare cold and warm Linux runner installs and required results with the local macOS run. Exercise the PR and main events on GitHub.
- The release rehearsals use substitute GitHub responses. They do not show that the installed App holds the permissions, that a tag rule lets it create the tag, or that a push of the release branch after a workflow file changed on main succeeds without the Workflows permission. A replacement App stops the release plan after a release of the old App ([#5220](https://github.com/holomush/holomush/issues/5220)).
- Confirm App permissions, tag protection and approval rules before setting `RELEASE_APP_LOGIN`. Follow the [release guide](../../site/src/content/docs/contributing/how-to/releases.md).
- Provision the trusted sandbox SSH host key. The deployment rehearsal used substitutes for SSH and registry responses. No release, cloud write or deployment took place.
