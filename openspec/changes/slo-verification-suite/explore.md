---
name: slo-verification-suite
mode: full
status: adopted
recall: done
---
# Exploration: slo-verification-suite

## Problem

Question: How does the repository keep one list of its performance targets, check each one every night in a place where the result means something, and keep wall-clock limits out of the lanes that gate a merge?

Why: The targets are spread over specs and tests, and each one is enforced in a different place or in none. A unit test with a wall-clock p99 turned `main` red on a busy runner (issue 5289), the benchmark check covers one package and runs only by hand, and the nightly soak fails every night with nobody told (issues 5056, 4741). The maintainer and each contributor whose unrelated pull request goes red have the problem. Tracking issue: 5291.

If nothing is done: Gating lanes keep going red from runner load, real regressions against a stated target stay unseen, and the nightly stays red and ignored.

- K1: The suite runs nightly (owner, issue 5291).
- K2: The suite owns timing targets, not test races. A test that waits on the wrong signal gets a fix and stays in the gating lane (issue 5291).
- K3: A missed target blocks a release (owner, issue 5291; the exact rule is a choice below).
- K4: Search for an existing check or tool before a new one: in-tree, then open source, then new (engram rule 7zy1161fh1).
- K5: Every acceptance criterion goes red under the bug it guards (engram rule wdn1abkmd6).
- K6: New scripts are Python under uv with a test (house rules; `scripts/tests/` and `scripts-tests.yaml` exist).

## Parts

- The registry of performance targets.
- The checker that runs a target and compares the result with its limit.
- The nightly workflow and its runner.
- The report of a failed run to a person.
- The rule and the lint that keep wall-clock limits out of the unit, integration and E2E lanes.
- The release rule for a missed target.
- The move of the targets that exist today into the registry.

## Facts

<!-- F1, F2. The source is a path, a command or a link -->

| id | fact | source |
|---|---|---|
| F1 | `benchmark-check.yml` runs only on `workflow_dispatch` since 2026-05-19, on runner `namespace-profile-linux-amd64-4x8`, and runs `scripts/check-benchmark-regression.sh`. | `.github/workflows/benchmark-check.yml` |
| F2 | The check script is bash. It runs `mise run test:bench` (count 3, benchtime 1s) for `./internal/access/policy/`, takes the mean ns/op, and fails above 110% of the row in `.benchmarks/baseline.txt`. On `main`, a baseline row with no result is a warning, not a failure. | `scripts/check-benchmark-regression.sh`, `mise.toml:142` |
| F3 | `.benchmarks/baseline.txt` holds 7 rows, all from the policy engine. Its header says the values are "maximum acceptable performance targets", so they are fixed limits and not measurements. | `.benchmarks/baseline.txt` |
| F4 | The tree holds 11 benchmarks in 3 files: 7 in `internal/access/policy/engine_bench_test.go`, 1 in `internal/command/alias_test.go`, 3 in `internal/store/migrate_test.go`. | `rg -n 'func Benchmark' --type go` |
| F5 | `nightly-soak.yml` runs at 06:00 UTC with three jobs: Event Bus Soak (8x16, `mise run soak:eventbus`), Integration (race) (4x8), Quarantine Health (4x8). No step reports a failure. | `.github/workflows/nightly-soak.yml` |
| F6 | The soak is one Ginkgo spec with the build tags `integration && soak`. It asserts publish count, row parity after a 1 minute drain, goroutine count and heap growth under 50 MB. It does not measure audit lag p99, which the spec also names. | `test/integration/eventbus_e2e/soak_test.go:28,137-161` |
| F7 | The last 8 runs of the nightly workflow failed. The projection writes about 365 rows/s against 1,000 events/s. Issue 5056 proposes batched audit writes in `internal/eventbus/audit/projection.go`, which is the crypto review surface. | `gh run list --workflow nightly-soak.yml`, issue 5056 |
| F8 | Issue 5290 lists 11 unit test sites with an upper wall-clock limit and 4 with a lower limit only. It sorts each into: cancel check (move to a fake clock), performance target (move to a benchmark), or hang guard. | issue 5290 |
| F9 | The fix for issue 5289 is commit `61e0a082` on the local branch `fix/alias-perf-unit-lane`, not yet pushed. It removes the wall-clock test, adds 4 `BenchmarkAliasCache_Resolve/*` rows at 909 ns, makes the script loop over two packages, and turns a missing result into a failure. | `git diff main` in that worktree |
| F10 | The invariant registry is one YAML file with a Go schema (`internal/invregistry`), a renderer (`cmd/inv-render`), a generate-and-diff lint (`mise run lint:invariants`) and a meta-test. A test binds an invariant with a `// Verifies:` comment. | `.claude/rules/invariants.md`, `mise.toml:99` |
| F11 | An accepted design for a full-system load harness exists (k6 with a custom build, 9 provisional SLOs, `.benchmarks/load-baseline.json`, a `nightly-load.yml` at 07:00 UTC). Nothing of it is built: no k6 file is in the tree, and issue 5132 tracks it as `design-needed`, priority low. Its invariants INV-TELEMETRY (from INV-LOAD-1..8) are in the registry as spec-only. | `docs/superpowers/specs/2026-05-28-load-perf-testing-harness-design.md` §4, §8; `docs/adr/holomush-evggu-*.md`; `docs/architecture/invariants.yaml:673,1908` |
| F12 | Targets that specs state today: policy `Evaluate()` p99 under 25 ms, attribute resolution under 2 ms, condition evaluation under 1 ms, cache reload under 50 ms (ABAC decisions 23 and 97); alias resolution from cache under 1 µs (commands design); soak at 1k events/s for 5 minutes with heap growth under 50 MB, no goroutine leak, audit lag p99 at most 5 s (event log design §8); `AuditEvent` RPC p99 at most 50 ms (event log design line 1566). `openspec/specs/` states none. | `docs/specs/decisions/epic7/general/023-*.md`, `097-*.md`; `docs/specs/2026-02-02-commands-behaviors-design.md`; `docs/superpowers/specs/2026-04-18-jetstream-event-log-design.md:1215,1566`; a search of `openspec/specs` for p99, p95, latency and throughput |
| F13 | CI uses three Namespace runner profiles: 2x4, 4x8 and 8x16. No workflow has `issues: write` or opens an issue. | `rg -n 'runs-on' .github/workflows`, `rg -n -i 'issues: write' .github/workflows` |
| F14 | A release is a squash merge of the pull request on `automation/release`, which a GitHub App keeps current. `scripts/release.py` and `scripts/release-pr.sh plan` decide whether a release is eligible. Neither reads a nightly result. | `site/src/content/docs/contributing/how-to/releases.md`, `scripts/release-pr.sh`, `scripts/release.py` |
| F15 | Custom Go analyzers live in `gorules/analyzers/` and run in `mise run lint:go` through `bin/custom-gcl`. `noremoteclockcompare` is a precedent for a clock rule with `analysistest` data. | `ls gorules/analyzers`, `mise tasks ls` |
| F16 | Issue 4741 asks for a failure report of the nightly soak and suggests one issue that is updated, not one per night. | issue 4741 |
| F17 | `events_audit` holds `timestamp` (event time, ns) and `inserted_at` (write time, ns), so audit lag p99 is one SQL query over the rows of a soak run. | `internal/store/migrations/000052_events_audit_partition.sql:117,124` |
| F18 | Outside the unit lane: 4 integration test sites compare an elapsed time with an upper limit (3 at 1 s, 1 at a named budget). No Playwright or vitest file compares an elapsed time with a limit. | `rg` over files with the `integration` build tag; `rg -n 'toBeLessThan' web/e2e web/src` |
| F19 | `golang.org/x/perf` is not a dependency of the module. `scripts/tests/` holds pytest files for the Python scripts, and `scripts-tests.yaml` runs them. | `rg -n 'golang.org/x/perf' go.mod`; `ls scripts/tests` |
| F20 | `python3 scripts/release.py eligible` runs in the `issue-gate.yaml` check of the pull request on `automation/release`, from the base checkout. `release-pr.yaml` refreshes that pull request on a push to `main` and when the Release workflow completes with success. | `.github/workflows/issue-gate.yaml:119-128`, `.github/workflows/release-pr.yaml:3-21`, `scripts/release.py:148` |
| F21 | The Python scripts read YAML with no package: `scripts/release.py` runs `yq -o=json` and parses the JSON. `yq`, `python` and `uv` are pinned in `mise.toml`. The invariant registry tooling is Go. | `scripts/release.py:45,61`, `mise.toml:9,11,32`, `internal/invregistry/registry.go:18` |
| F22 | `golangci-lint` has no build tags in its config, so `mise run lint:go` does not analyze files with the `integration` tag. `run --build-tags` and `--enable-only` exist in the pinned major version. | `.golangci.yaml:1-5`, `.custom-gcl.yml`, https://golangci-lint.run/docs/configuration/cli/ |
| F23 | All 13 upper-limit sites read so far have one of two shapes: `elapsed := time.Since(start)` then testify `Less(t, elapsed, limit)`, or gomega `Expect(elapsed).To(BeNumerically("<", limit))`. The removed alias test stored `time.Since(start).Nanoseconds()` in a slice, sorted it, and failed in an `if p99 > limit { t.Errorf }`. | issue 5290 sites, `internal/command/alias_test.go:1077-1098` on `main` |
| F24 | The audit row column `timestamp` is the JetStream store time from the test process, and `inserted_at` is `now()` of the Postgres host. Both are epoch nanoseconds in a `BIGINT`. The nightly uses Testcontainers Cloud, so the two clocks are on different machines. | `internal/eventbus/audit/projection.go:313-395`, `internal/store/migrations/000052_events_audit_partition.sql:117,124`, `.github/workflows/nightly-soak.yml:33` |
| F25 | The check `Issue Gate` is not a required check of the `main` ruleset, and issue 4895 that would make it one is open. The release plan (`scripts/release-pr.sh plan`) asks for the tag after `release.py reviewed` accepts the merged release pull request. `release-pr.yaml` starts the plan on a push to `main`, by hand, and when the Release workflow completes with success. | `gh api repos/holomush/holomush/rulesets/11923801`, issue 4895, `scripts/release-pr.sh:11-31`, `.github/workflows/release-pr.yaml:3-21` |
| F26 | k6 passes the end-of-test numbers to a `handleSummary(data)` function of the script, which can write a JSON file. A value is at `data.metrics.<name>.values["p(99)"]`, and the option `summaryTrendStats` must name `p(99)`, which is not in its default. A failed k6 threshold gives a non-zero exit code. | https://github.com/grafana/k6-docs/blob/main/docs/sources/k6/v2.4.x/results-output/end-of-test/custom-summary.md |
| F27 | The invariant registry holds the two harness rules that this change touches: INV-TELEMETRY-4 (the verdict comes from the k6 exit code) and INV-TELEMETRY-5 (thresholds gate against `.benchmarks/load-baseline.json`). Both are `binding: pending`. | `docs/architecture/invariants.yaml:1935-1949` |
| F28 | `mise run test:bench` runs every benchmark of one package and takes the package, the count and the time from `BENCH_PACKAGE`, `BENCH_COUNT` and `BENCH_TIME`. | `mise.toml:141-143` |

## Assumptions

<!-- A1, A2. The status is open, tested, accepted or broken. The memory is the id of the engram record, or none: <reason> -->

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | On a fixed Namespace profile, the median of 5 benchmark runs stays under a spec ceiling when the code is healthy, so a blocking row does not go red from runner load alone. | Releases block on noise. The row is set to report-only by a pull request until its limit or its statistic is corrected. | accepted | Not measured before the change. The operator accepted it on the condition of C16: no benchmark row blocks until 7 nightly runs in a row measured it under its limit. | none: the change tests it in its own promotion task, and the result goes into the registry |
| A2 | The conclusion and the age of the latest finished run of the nightly workflow on `main` say enough for the release rule. | A release passes on a stale or partial result. | tested | The age limit of 3 days covers a disabled schedule (C1). A measuring job fails on a blocking miss, so the conclusion cannot be `success` with a blocking miss. | none: a property of the design, not a fact about the world |
| A3 | The clock difference between the runner and the Postgres host can be measured in the soak with one `SELECT now()` round trip and removed from the lag. | Audit lag p99 is wrong by the clock difference. | tested | F24. The round trip gives the database time at the midpoint of two local readings, and the limit is 5 s against a round trip of milliseconds. | none: a property of the design |

## Choices

<!-- C1, C2. A thing that the change leaves out is a choice too. decided is operator or agent. hard (hard to undo), notice (the operator notices it in use) and shown (the operator saw it) are yes or no -->

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | What is the exact rule for "a missed target blocks a release"? | The release plan refuses while the latest finished nightly run on `main` missed a blocking target, or while that run is older than 3 days. Each registry row is blocking or report-only. A waiver is a pull request that sets the row to report-only. | operator | no | yes | yes |
| C2 | Is issue 5056 fixed first or folded into this change? | Neither. 5056 stays a separate fix with its own crypto review, in parallel. This change registers the soak targets as report-only with a link to 5056. The pull request that closes 5056 sets them to blocking. | operator | no | yes | yes |
| C3 | Which runner size? | Benchmarks on 4x8 and the soak on 8x16, as today. The workflow file names the runner of each job. A registry row does not repeat it. | operator | no | yes | yes |
| C4 | How does a failed run reach a person? | The workflow uses `gh` with the built-in token. One issue per missed blocking target, found again by its exact title, with the labels `bug`, `priority::high` and `slo-miss`, assigned to the owner. A later miss adds a comment. The first green run closes it with a comment. A job that ends with no results file gets its own issue of the same kind. | operator | no | yes | yes |
| C5 | Where does the list of targets live? | A new `docs/architecture/performance-targets.yaml`, one row per target: id, summary, source spec, limit, unit, state, tracking issue, job, and either a benchmark or a metric name. It is the only place where a limit is written, and it replaces `.benchmarks/baseline.txt`. Every limit is an upper limit. An id is the key of the failure issue: a renamed target is a new row, and the next report run closes the issue of the old id. | operator | yes | yes | yes |
| C6 | How does the change treat the unbuilt load harness and the other stated targets that nothing measures? | The registry holds only rows that a nightly job measures. There is no `unchecked` row: issue 5132 keeps the harness targets until the harness exists. The harness connects through the measurements file: k6 writes its numbers with `handleSummary`, the registry judges them, and the harness is one more job of `slo-nightly.yml`. This change rewrites INV-TELEMETRY-4 and INV-TELEMETRY-5 to say so, and puts a note on the harness design and on issue 5132. It builds no part of the harness. | operator | no | yes | yes |
| C7 | Who judges the soak limits? | The soak test keeps its correctness checks and writes its measurements to a file. The checker compares each with its registry row. Audit lag p99 gets its first check. | operator | no | yes | yes |
| C8 | How are the existing wall-clock sites cleared? | Issue 5290 stays its own work and gets the 4 integration sites added. The lint task of this change starts after 5290 closes, and its acceptance is a clean tree with no suppression. The other parts do not wait. | operator | no | yes | yes |
| C9 | In which language is the checker? | Python: one script `scripts/slo.py` with tests in `scripts/tests/test_slo.py`. It reads the registry through `yq` as `scripts/release.py` does (F21). Nothing in the check needs a compiled tool: it starts commands and compares numbers. Go stays where it must: the lint analyzer and the soak test. | agent | no | yes | yes |
| C10 | Which workflow runs the suite? | A new `slo-nightly.yml` at 06:00 UTC with a benchmark job (4x8), a soak job (8x16) and a report job. The soak job leaves `nightly-soak.yml`, which keeps the race and quarantine jobs. `benchmark-check.yml`, `scripts/check-benchmark-regression.sh` and `.benchmarks/baseline.txt` are deleted. | agent | no | yes | yes |
| C11 | Where does the release rule run? | At the tag. `scripts/release-pr.sh plan` runs `python3 scripts/release.py nightly` before it asks for the tag, and stops when the latest finished run of `slo-nightly.yml` on `main` failed or is older than 3 days. A run started by hand counts, so a manual run after a fix clears the rule. `release.py eligible` runs the same rule, so the check on the release pull request is red as an early warning. `release-pr.yaml` also starts when the nightly workflow completes with success, so a waiting tag is made without a new push. | operator | no | yes | yes |
| C12 | What is the lint? | A Go analyzer `wallclocklimit` in `gorules`. It reports an upper limit on an elapsed wall-clock time in a test file. `mise run lint:go` covers unit tests, and a second run with the `integration` build tag covers integration tests. Playwright has no such site today and no lint: review enforces the rule there. | agent | no | yes | yes |
| C13 | Which statistic does a benchmark row use? | The median ns/op of 5 runs of 1 s, compared with the fixed limit of the row. There is no comparison with an earlier run, so no baseline file and no `benchstat`. Each policy limit is the `baseline.txt` number, without the 10% that the old script added. The four alias limits are 1000 ns/op, which is the target of the commands design. | agent | no | no | no |
| C16 | Do benchmark rows block from the first day? | No. Every benchmark row starts report-only. A task of the change promotes a row to blocking after 7 nightly runs in a row under its limit, with the run links in the pull request. | operator | no | yes | yes |
| C14 | What does a report-only miss do? | It is listed in the summary of the run with its tracking issue. It opens no issue and does not fail the job. Only a blocking miss opens an issue. A row with no result counts as a miss. An open `slo-miss` issue whose id is no longer a blocking row is closed with a comment. | agent | no | yes | yes |
| C15 | What is not in the change? | The fix of issue 5056, the fixes of issue 5290, the k6 harness, a history or trend view of results, a benchmark gate on pull requests, a failure report for the race and quarantine jobs of `nightly-soak.yml`, a registry lint, a test that reads the registry, a workflow or a document, and the step that makes `Issue Gate` a required check (issue 4895). | agent | no | yes | yes |

## Options

<!-- Two rows or more for each choice with hard: yes. One of them does not take for granted what the others do. depends on holds assumption ids, or none -->

| choice | option | depends on | source |
|---|---|---|---|
| C5 | Own YAML file that the Python script reads. The id is the key of the failure issue. | none | F10, F21 |
| C5 | A new scope in `invariants.yaml`. The number, unit and runner go into new fields of `internal/invregistry`. | none | F10 |
| C5 | Keep `.benchmarks/baseline.txt` and add rows. It stores no id of its own: the benchmark name is the key, so no id is stored outside the file. | none | F2, F3 |

## Stored names

<!-- N1, N2. Each thing whose name or key is stored, and what happens for each event. "not supported: <reason>" is an answer -->

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | Target id (registry row, title of the failure issue, results file) | not supported: a new name is a new row. The next report run closes the open issue of the old id, and opens one for the new id if it misses (C14). | The source spec can move: edit `source`. The id stays. | The loader rejects two rows with one id. | not supported: remove both rows and add a new one. | A removed id that returns gets a new issue, because the report reads only open issues. |
| N2 | Metric name in the measurements file that a row reads | A rename on one side only leaves the row with no result, which counts as a miss, so the run shows it. | The file path comes from the environment variable `SLO_MEASUREMENTS_FILE`, which the script sets. | Two rows may read one metric with different limits. | not supported: one metric is one number. | A removed metric that returns has the same meaning as before, or it gets a new name. |
| N3 | Issue label `slo-miss` | The label name is one constant in `scripts/slo.py`. The report creates the label when it is missing, so a rename in GitHub alone brings the old name back and the renamed label is unused. | not supported: a label does not move. | not supported: a label is not copied. | not supported: labels are not merged. | The report creates it again. Open issues that lost the label are found no more, so one duplicate issue per missed target can appear. |
| N4 | Workflow file name `slo-nightly.yml`, which `scripts/release.py` reads | `gh run list -w` fails for an unknown file, so the rule fails closed: no tag, and a red check on the release pull request. | not supported: workflows live in one directory. | not supported: one workflow. | not supported: one workflow. | The run history starts again, so the rule refuses until the first run finishes. |

## Prior art

<!-- P1, P2. The verdict is adopt, wrap, borrow, build or not-searched. A source is an https link that was opened -->

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | Read `go test -bench` output | borrow | "Go benchmark regression CI benchstat noisy shared runners threshold nightly" | https://pkg.go.dev/golang.org/x/perf/benchfmt | `benchfmt` is the format reader of the Go team. The suite needs one value per line, which the in-tree bash script already reads (F2). The change ports that parse to the Python script and follows the documented format, with no new dependency. |
| P2 | Fail a run when a benchmark is slower than an earlier run | build | "Go benchmark regression CI benchstat noisy shared runners threshold nightly" | https://github.com/golang/go/issues/20728 | `benchstat` compares two samples and gives no failing exit code. The suite compares one sample with a fixed limit from a spec, so a two-sample tool does not fit (C13). |
| P3 | Tell a person about a failed scheduled run, one issue and no duplicates | build | "GitHub Actions scheduled workflow failure create or update single issue deduplicate action" | https://golangci-lint.run/docs/configuration/cli/ | Third-party actions for this exist. The change uses `gh` with the built-in token: no new pinned action, and the issue is per target with a close on green, which those actions do not do. The source column holds the one page opened in this search round that the design depends on (lint flags, F22). No page on the issue pattern could be opened. |
| P4 | A registry in one YAML file under `docs/architecture/` | borrow | in-tree: `rg -n 'invregistry'` | https://github.com/holomush/holomush/blob/e31ab3a3/internal/invregistry/registry.go | The invariant registry gives the place and the shape of one row per entry (F10). The change does not copy its renderer or its meta-test. |
| P5 | A custom lint for a clock rule | borrow | in-tree: `ls gorules/analyzers` | https://github.com/holomush/holomush/blob/e31ab3a3/gorules/analyzers/noremoteclockcompare/plugin.go | `gorules/analyzers/noremoteclockcompare` gives the layout, the plugin registration and the `analysistest` data (F15). |

## Walkthrough

- A contributor adds a benchmark for a spec target. They add a row to `docs/architecture/performance-targets.yaml`:

  ```yaml
  - id: command.alias-resolve.system-alias
    summary: Alias resolution from cache, system alias
    source: docs/specs/2026-02-02-commands-behaviors-design.md
    limit: 1000
    unit: ns/op
    state: report-only
    tracking: 5291
    job: bench
    bench:
      package: ./internal/command/
      name: BenchmarkAliasCache_Resolve/system_alias
  ```

- They run `mise run slo -- run bench` and see one line per row of the job:

  ```text
  | target                             | limit      | value     | state       | result |
  | command.alias-resolve.system-alias | 1000 ns/op | 212 ns/op | report-only | pass   |
  ```

- At 06:00 UTC `slo-nightly.yml` runs. The summary of each job shows the same table. A report-only row that missed shows its tracking issue.
- After 7 nightly runs in a row under the limit, a pull request sets the row to `blocking` and links the runs.
- A later change makes alias resolution slow. The next nightly run is red. An issue appears, assigned to the owner:

  ```text
  SLO missed: command.alias-resolve.system-alias
  labels: bug, priority::high, slo-miss
  Limit: 1000 ns/op. Measured: 1840 ns/op. Source: docs/specs/2026-02-02-commands-behaviors-design.md
  Run: https://github.com/holomush/holomush/actions/runs/<id>
  ```

- The next red night adds a comment with the new value. The check on the release pull request is red with `Nightly SLO run failed: <run url>`. If the release is merged anyway, the release plan stops with the same message and makes no tag.
- The fix merges. The owner starts the nightly workflow by hand, or waits for 06:00. The run is green, the issue gets a comment and closes, and the release plan makes the waiting tag.
- A contributor writes a unit test with `assert.Less(t, time.Since(start), 50*time.Millisecond)`. `mise run lint` reports `wallclocklimit: upper limit on elapsed wall-clock time in a test; use a fake clock, or register a performance target`.
- Later, the load harness adds a k6 job. Its script writes `{"say_broadcast_p99_ms": 212.4}` to the measurements file from `handleSummary`, and its targets are rows with `job: load` and `metric: say_broadcast_p99_ms`. The script and the report need no change.

## Risks

<!-- R1, R2. The outcome is tested, designed-out or accepted -->

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | A blocking row goes red from runner load and blocks a release. | designed-out | C16: a benchmark row starts report-only and becomes blocking only after 7 nightly runs in a row under its limit. Also the median of 5 runs, a fixed runner, and a reviewed switch back to report-only. |
| R2 | A release passes with a red nightly, because the check on the release pull request is not required and is evaluated only on an event of the pull request. | designed-out | C11: the hard stop is at the tag, which reads the nightly result at that moment. The age limit of 3 days catches a run that never came. |
| R3 | The soak rows are report-only while 5056 is open, so the nightly is green while the soak cannot drain. | accepted | The operator chose this in C2. The run summary lists the rows with issue 5056. |
| R4 | The lint misses a shape, and a wall-clock limit enters a gating lane again. | designed-out | The analyzer test data holds the three known shapes of F23, including the slice shape of issue 5289. The rule text in the testing rules covers what the lint cannot see, and review enforces it. |
| R5 | The lint reports a correct test that runs on a fake clock. | designed-out | The analyzer skips code inside a `testing/synctest` `Test` call and files with the `soak` build tag. A line-scoped `//nolint:wallclocklimit` with a reason stays possible, as for every analyzer. |
| R6 | Clock difference between the runner and the Postgres host changes the audit lag. | designed-out | A3. |
| R7 | The report job cannot write issues, and a miss reaches nobody. | designed-out | The report job fails when `gh` fails, the workflow is red, and the release rule stops on the red run. |
| R8 | A release that is merged against a red check stays without a tag, and `main` holds a version that is not published. | accepted | The operator chose the stop at the tag in C11. The plan run is red with the reason, and the tag is made by the first plan run after a green nightly. |
| R9 | The registry is one more list that goes stale. | designed-out | C5, C6: the file is the only place of a limit, and every row runs each night. A row whose benchmark or metric is gone has no result, which counts as a miss. |

## Attack

<!-- The session attacks its own record. looked at names the rows and files that you read for the check. found is none, or ids of ## Objections -->

| check | looked at | found |
|---|---|---|
| premise | C5 options, N1-N4, A1-A3, C11, F25 | O1, O5 |
| old-data | F2, F3, F9, C10: the 7 rows of `.benchmarks/baseline.txt`, the 4 alias rows of commit `61e0a082`, open issues 4741 and 5056; `rg -n b.Run internal/command/alias_test.go`; F27 | O2, O7 |
| evidence | A1-A3 against F3, F24, C1; C1-C8, C11 and C6 against the five answer rounds of the conversation | O3 |
| cells | C1-C16 columns hard and notice | none |
| undecided | Walkthrough against C1-C16; R1-R9; Parts | O4 |
| unasked | Parts and C6, C14 against issue 5291 and the fourth round | O6 |
| prior-art | P1-P5 and the opened pages | none |
| contradiction | C2 against C4 and C14; C8 against C12; K2 against C15; C6 against F27 | none |

## Objections

<!-- O1, O2. What the attack found. A point that a builder can settle alone is no objection. against is a row id. The answer is fixed, refuted or accepted. shown is yes or no -->

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C11 | The rule read only scheduled runs, so after a fix the owner could not release until the next night, and a builder who followed the row would ship that. | fixed | C11 counts a run started by hand on `main`. | yes |
| O2 | C10 | The fix of issue 5289 is not on `main`. If the registry task assumed its alias rows, a builder would find no such rows in `baseline.txt`. | fixed | The sub-benchmarks `system_alias`, `player_alias`, `registered_command` and `no_match` exist on `main` (`rg -n b.Run internal/command/alias_test.go`), so the registry adds the four alias rows itself and deletes `baseline.txt` whether or not 5289 merged. | yes |
| O3 | A1 | No measurement supports A1. | fixed | The operator chose C16 in the third round: rows start report-only and are promoted on evidence. | yes |
| O4 | C14 | No choice said what happens to an open failure issue when its row is removed or waived, so it would stay open for ever. | fixed | C14 closes such an issue on the next report run. | yes |
| O5 | C11 | The first form of C11 put the rule only into the check on the release pull request. That check is not required (F25), so a builder who followed the row would ship a rule that stops nothing. | fixed | The operator chose the stop at the tag in the fifth round. | yes |
| O6 | C6, C9 | The first design held a general checker in Go, rows that nothing runs, a registry lint and a meta-test. The operator did not ask for them, and k6 would replace the checker first. | fixed | The operator chose the slim registry in the fourth round: Python script, only rows that run, no lint and no test of the registry. | yes |
| O7 | C6 | The harness design and two registered invariants say that k6 decides and that limits live in `.benchmarks/load-baseline.json`. A builder of the harness would add a second place for limits. | fixed | The operator chose "k6 measures, registry judges" in the fifth round. The change rewrites INV-TELEMETRY-4 and INV-TELEMETRY-5 and notes the harness design and issue 5132. | yes |

## Not yet specified

- Whether the race and quarantine jobs of `nightly-soak.yml` get a failure report too. They are outside the scope of timing targets (C15).
- Whether the soak keeps the race detector on. It is on today, and this change does not alter the conditions of a measurement.

