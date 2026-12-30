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

The nightly quarantine job now sets `HOLOMUSH_RUN_QUARANTINED` on its E2E step, and `compose.e2e.yaml` passes it to the Playwright container. A local run of the job's command, `mise run --skip-deps test:e2e:cover -- --grep @quarantine`, with a temporary tagged spec gave `No tests found` without the variable. With the variable, the spec ran and passed. The changed job ran on GitHub in run 52122413696, and its E2E step found no tagged spec. Its E2E step is allowed to fail, so a run that selects no spec still passes. No spec carries the tag today.

## Toolchain evidence

The commit before the migration (`3fe08d0c`) asked for these versions in different places:

| Tool | Sources before the migration | Now |
| --- | --- | --- |
| pnpm | 11.28.9 in `web/package.json`, 11.9.0 in `ci.yaml`, 11.0.3 in `release.yaml` | 11.28.9 in `mise.toml` and `web/package.json` |
| Node | the floating major `24` in both workflows | 24.21.0 |
| Buf | a pinned download in one CI job, `bufbuild/buf-setup-action@v1` with no version in another | 1.67.0 |
| Go | 1.26.10 in `go.mod`. A host with Go 1.27.5 used 1.27.5, and a character name test failed | 1.26.12, with `GOTOOLCHAIN=local` |

Renovate holds Go below 1.27 for the `go.mod` directive and for the mise pin, until the custom linter and the Unicode tests support the next release.

A clean setup ran on macOS arm64 in a new clone of `1dcef736`, with an empty home directory, a minimal `PATH`, and a substitute `go` that reports 1.99.0 as the first entry of that `PATH`:

- `mise install --locked` installed 34 tools in 17 seconds. The second run installed nothing. `git status` was empty after each run.
- `mise exec -- go version` printed 1.26.12, so the pin won over the host program. `mise run tools:check` passed.
- The 34 tool versions are the same as the 34 that the Lint job of CI run 51976312363 installed on Linux x64. They are the pins of `mise.toml` at that commit, which include the formatters, Bun, Python, uv, Cog and the release tools.
- `mise exec -- hk install --mise` and `mise exec -- hk check` passed. No global Git setting changed.
- `mise run test` passed with 11,709 cases and 3 skipped in 88 seconds. The migration sample above has 11,707 cases and 3 skipped, and the base sample has 11,891 cases and 4 skipped, with the two failures that the table note names. No unrelated failure remains.
- `mise run lint:vuln` found no vulnerability, and the separate Vuln job of the same CI run passed.
- A commit of one README line ran the hooks in 0.3 seconds. Only the conflict step and the subject step ran.

`mise run pr-prep` failed in that clone, in 14 release tests. The system bash of macOS is 3.2, and before bash 4.1 a failed `[[ ]]` command does not stop a script under `set -e`. Five guards of `scripts/release-pr.sh` had that form, so under that shell the plan went on after a failed guard. The release workflow runs on Linux with bash 5, where the guards stopped the script. Each guard now ends in `|| exit 1`. Where `/bin/bash` is older than 4.1, every release test runs under that shell as well as under the first `bash` on `PATH`. With each guard removed in turn, a test failed. The review of this change found three more guards of that form in `mise-tasks/workspace/new`, which have the same fix and no test, and two defects that do not depend on the shell: a failed GitHub call ended the plan as a success, and the tag operation could delete a remote tag when it found no release merge. Both have a fix and a test. With that fix the gate stopped at `scripts/build-plugins.sh`, which uses an associative array, a feature that bash 3.2 lacks. The project therefore needs bash 4.1 or later. `mise run tools:check` now fails with a message when the first `bash` on `PATH` is older, the fast gate runs that check, and the README states the requirement. With only the system bash the gate now stops in under a second with that message. With bash 5.3 first on `PATH`, `mise run pr-prep` passed in the clean clone in 179 seconds and left no generated difference.

The CI logs showed a second defect. The shared setup action passed `install: false` to `jdx/mise-action` and ran the installation in a later step. The action saves its tool cache only after its own installation, so no cache existed and each job installed all 34 tools: 35 to 83 seconds in the four jobs read. The action now runs the locked installation itself. A restored tool is not checked against `mise.lock` again, so the cache is an input of the setup action and is off by default. At first only the Vuln and Build jobs of `ci.yaml` turned it on, because they receive no secret. Since issue 5277 the Lint, Test, Integration Test and E2E Test jobs turn it on too. That issue records why the owner accepts the cache in jobs that receive a secret. `scripts/tests/test_ci_setup.py` keeps the cache of the setup action off in every other workflow, which includes the workflows that publish or deploy. It also lists the secrets that each cached job receives. The nightly jobs also install every tool from the lock, so a nightly job has no warm run.

On pull request 5223, CI run 51982369604 gave the cold and the warm result on Linux x64. In the first attempt the Vuln job found no cache, installed 34 tools in 36 seconds and saved the cache. The Build job installed them in 75 seconds, and the Lint job, which had no cache then, in 68 seconds. That attempt passed all required checks, which include the generated code check with Buf and the documentation build. In a second attempt of the Vuln job, the cache came back in 10 seconds and the installation step installed no tool. The whole job took 23 seconds. Its 34 tool versions are the same as those of the clean macOS setup.

## Task migration evidence

This section covers the open tasks of the change `replace-go-task-with-mise`. The runs used macOS arm64 with Docker and commit `638942d3`.

### Inventory

The base Taskfile at `3fe08d0c` has 94 entries. `mise tasks ls` lists 103 tasks now. 89 names are in both lists, 5 old names are gone and 14 names are new. The table in "Task migration" gives the decision for each of the 5. The other 89 are kept.

| Property of the old Taskfile | Count | Now |
| --- | ---: | --- |
| Lines outside the Taskfile that name a Task command | 211 | None in active files. They were in scripts, agent hooks and agents, `CLAUDE.md`, workflows, templates, the README, the contributor guide, Renovate, the Dockerfile and GoReleaser. |
| Command names in those lines | 43 | 40 have a mise task of the same name. `release:cut` is retired. `lint:shellcheck` and `test:agents` were never Taskfile entries. |
| Entries that take arguments after `--` | 10 | 9 are file tasks that pass `"$@"`. `release:notes:collect` is retired. |
| Named variables | 8 | `RACE`, `FUZZ_TIME`, `FUZZ_PACKAGE`, `BENCH_TIME`, `BENCH_PACKAGE` and `BENCH_COUNT` are environment variables. `tag` is the positional argument of `release:deploy`. `increment` went with `release:cut`. |
| Entries with deferred cleanup | 2 | `test:e2e` and `test:e2e:cover` call `scripts/e2e.sh`, which cleans up in an exit trap. |

Ten lines still named a Task command. Nine were in the two files of the invariant registry and one was in the test data note of the `adr-extractor` agent. This change corrects them.

In a new clone with empty Go and lint caches, `mise run pr-prep` passed in 228 seconds. Two more runs with the caches filled passed in 301 and 157 seconds. The unit tests run with `-count=1`, so a filled cache does not skip them, and the load of the machine decides the difference.

### Behavior cases

The cases for scoped test arguments, workspace output, path routing, gate results and stale generation were written after the runner changed, not before. They run with no Task executable: the clean clone and the CI runners have none. With one command broken at a time, a case failed in each of 8 runs. The breaks were dropped test arguments, extra output from `workspace:new` and an empty diff routed to the docs lane. They were also every diff routed to the docs lane, a result file with exit 0 and an ignored forced full lane. The last two were a stale grammar that passes and an exempt mixed diff.

`scripts/e2e.sh` had no case. Nine cases now run it with substitutes for `docker` and `go`. The routing step had cases for the push event only. Eleven more cases cover a pull request that replaces `scripts/gate.py` or adds a module that the gate imports, a base with no gate and a base branch that moved ahead. They also cover three bases that Git cannot compare and the Lint job's check for a routing decision. With that code broken one way at a time, a case failed in each of 18 runs.

The branch review found one defect in the routing step. The gate of the base ran from the checkout, so a pull request that added `scripts/tempfile.py` ran its own code inside the gate and could select the docs lane. The step now runs the gate from a copy outside the checkout with `python3 -I`, and a base with no gate selects the full lane directly.

### Operational commands

| Command | Result |
| --- | --- |
| `migrate:status`, `migrate:up`, `migrate:down` | On a Postgres container made for the run: version 0, then 57, then 56 after one rollback. The container was removed. |
| `dev:down`, `dev:clean` | With a recording `docker` first on `PATH`: `docker compose down` and `docker compose down -v`. |
| `clean` | Removed seven marker paths. No tracked file changed. |
| `test:verbose`, `plugin:validate` | The selected test ran. A wrong package, a wrong plugin and a missing argument each failed. |
| `test:int:focus` | One spec selected by `-ginkgo.focus` ran and passed. |
| `test:bench` and the benchmark check | 7 of 7 benchmarks under their limits. The check reads `BENCH_PACKAGE`, and `test:bench` reads the count and the time. |
| `lint:proto`, `lint:actions`, `docs:linkcheck` | Passed. The link check scanned 110 links after one site build. |
| `RACE=-race mise run test:int` | 12,237 cases, 6 skipped, 243 seconds. |
| `docker:build:cover` | Built the image. |
| `soak:eventbus` | Ran 25 specs. One failed: heap growth of 223 MB against the 50 MB ceiling. The nightly job failed on this step in the eight runs read from 6 to 13 November, before the migration. |
| `HOLOMUSH_RUN_QUARANTINED=1 mise run test:int` | 12,237 cases, 3 skipped, 1 failed: four specs of the resilience harness, which is quarantined. The nightly step has `continue-on-error`. |
| `test:e2e:cover -- --grep @quarantine` | Playwright found no test and exited 1, because no browser spec carries `@quarantine`. The script still removed its containers. The nightly step has `continue-on-error`. |

`migrate:plugin-actors-cutover` truncates `events_audit` and purges a stream. The design forbids a smoke test of it, so it was read and not run. It stops with no `DATABASE_URL`.

### CI routing

The rule set `protect-main` requires seven results: Build, Lint, Test, Integration Test, E2E Test, Vuln and Conventional Commit (PR title).

| Event | Run | Result |
| --- | --- | --- |
| Pull request, documents only | 5208 | `route` and Lint ran. The other five CI jobs were skipped. |
| Push to `main`, documents only | Merge of 5208 | The same. |
| Pull request, code and documents | 5223 | Each of the seven names once, all passed. |
| Push to `main`, code | Merge of 5223 | Each of the six CI names once, all passed. |
| Pull request with a failed test | 5221, run 51961714806 | E2E Test failed and the other five passed, so the required result failed. |
| Edit of a pull request | 5223 | The title check ran again. A push followed by an edit gives two runs of that check on one commit, one for each event. |

A document that names an unregistered invariant (`INV-CRYPTO-9999` in an OpenSpec design) made `mise run test:registry` fail, and the docs lane runs that task. A manual dispatch has no base, and the routing step selects the full lane for an empty base. `ci-docs-skip.yaml` is gone. The site workflow has a job named `build`, which differs from the required `Build` only in case.

### Other workflows

| Workflow | Checked |
| --- | --- |
| `buf.yml` | Runs on `main` only. `BUF_TOKEN` is on the publish step only, after `lint:proto`. |
| `scripts-tests.yaml` | The path filter names `mise*` and `mise-tasks/**`. It runs the Python tests, one site build and the Bats tests. The filter now names `ci.yaml` too, because the gate tests run two of its steps. |
| `site.yml` | The path filter names the tool files, the workflow and the setup action. It publishes on `main` after a push, a manual dispatch or a completed release, and never from a pull request. The design names pushes only. The release trigger came with task 4.2 of `harden-release-and-deployment`, which feeds the release notes into the site. No recorded decision covers the manual dispatch. |
| `benchmark-check.yml` | Manual dispatch only. |
| `nightly-soak.yml` | The image build is a step of its own with no `continue-on-error`. Only the two quarantine steps have it. |
| `issue-gate.yaml` | Reads the policy of the base. It has `pull-requests: write` for its label. |

Each of the six has `contents: read`. Two checkouts kept the job token: the one in `benchmark-check.yml` and the `soak` job of the nightly workflow. Both now set `persist-credentials: false`.

## Evidence still needed

- The nightly jobs ran with the shared setup in run 52122413696 on `main`. Each of its three jobs installed 34 tools from the lock with no cache. The versions equal those of `mise.lock`. The setup step of the soak job took 27 seconds. The Integration (race) and Quarantine Health jobs passed. The two quarantine steps of that job failed, which `continue-on-error` allows. The Event Bus Soak job failed in its test, not in the setup. The test published 1,000 events for each second for 5 minutes. After that, the audit projection did not drain in 60 seconds. Issue 5056 tracks that rate. The first push run on `main` after pull request 5223 (run 51985701667) found no cache, installed 34 tools in 39 seconds in the Vuln job and saved the cache. On pull request 5225, the Vuln job of CI run 51991902904 restored that cache in 10 seconds, and the installation step installed no tool. A run on `main` that restores it is not yet shown.
- The release rehearsals use substitute GitHub responses. They do not show that the installed App holds the permissions, that a tag rule lets it create the tag, or that a push of the release branch after a workflow file changed on main succeeds without the Workflows permission. A replacement App stops the release plan after a release of the old App ([#5220](https://github.com/holomush/holomush/issues/5220)).
- Confirm App permissions, tag protection and approval rules before setting `RELEASE_APP_LOGIN`. Follow the [release guide](../../site/src/content/docs/contributing/how-to/releases.md).
- Provision the trusted sandbox SSH host key. The deployment rehearsal used substitutes for SSH and registry responses. No release, cloud write or deployment took place.
