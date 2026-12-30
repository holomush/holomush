---
verdict: approve
phase: plan
reviewed_at: 2026-12-30T19:07:16+00:00
head: 61a3469722cd41a7c98a787d1ab0398e3e9b9ae6
round: 4
next_id: 18
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| one registry of performance targets | goal | The registry is the only source of a limit |
| checked nightly | goal | A benchmark row is judged by the median of its runs; A metric row is judged from the measurements file; A row with no value counts as a miss; Only a blocking miss fails a job; A failed or stale nightly run stops the release tag |
| Add `docs/architecture/performance-targets.yaml`. It is the only place where the limit of a performance target is written. It holds only targets that a nightly job measures. Each row is `blocking` or `report-only`. | what-changes | The registry is the only source of a limit |
| Add `scripts/slo.py`. It runs the benchmarks of a job, or reads the measurements file that a command wrote, compares each value with the limit of its row, and fails on a missed blocking row. It also opens, updates and closes one GitHub issue per missed blocking row. | what-changes | The registry is the only source of a limit; A benchmark row is judged by the median of its runs; A metric row is judged from the measurements file; A row with no value counts as a miss; Only a blocking miss fails a job; Each missed blocking target has one open issue; A job with no results reaches a person; A failed report is not silent |
| Add the workflow `slo-nightly.yml` at 06:00 UTC with a benchmark job, a soak job and a report job. The soak job moves there from `nightly-soak.yml`. | what-changes | Only a blocking miss fails a job; A job with no results reaches a person; A failed report is not silent; A failed or stale nightly run stops the release tag |
| Change the soak test so that it writes audit lag p99, heap growth and goroutine growth to the measurements file. It keeps its correctness assertions and loses its two limits. Audit lag p99 gets its first check. | what-changes | A metric row is judged from the measurements file; The registry is the only source of a limit |
| Stop a release at the tag while the latest finished nightly run on `main` failed or is older than 3 days. The check on the release pull request shows the same result as an early warning. | what-changes | A failed or stale nightly run stops the release tag; The release pull request shows the nightly result |
| Add the Go analyzer `wallclocklimit`, which reports an upper limit on an elapsed wall-clock time in a unit or integration test. This part starts after [#5290](https://github.com/holomush/holomush/issues/5290) closes. | what-changes | A gating test sets no upper limit on elapsed wall-clock time |
| Connect the unbuilt k6 load tests ([#5132](https://github.com/holomush/holomush/issues/5132)) to the suite: k6 measures and writes the measurements file, and the registry judges. Rewrite INV-TELEMETRY-4 and INV-TELEMETRY-5 to say so. | what-changes | A metric row is judged from the measurements file |
| **BREAKING** Delete `.github/workflows/benchmark-check.yml`, `scripts/check-benchmark-regression.sh` and `.benchmarks/baseline.txt`. `mise run slo -- run bench` replaces the manual benchmark check. | what-changes | The registry is the only source of a limit; A benchmark row is judged by the median of its runs |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 57424ec47770a342f59d1675989f030a8c6bc51c | ee1397c5621fac43abacbc9b6c1f8492bfcfa1668c2f8ad115f1a54a432f6d76 | d5d87cdb2c38 | changes-requested | 17 | 0 | 0 | 0 |  |
| 2 | plan | check | c7453dc9774a76a80ed28e5396370f676073cb57 | df0b8f83849196991ca3806b1e2c48a7c1dcd622c5adcb55a6d6c10409d0ce75 | aa5a1ba43ae8 | approve | 0 | 0 | 0 | 0 |  |
| 3 | plan | check | 9920e4e385d8ac2013bfb5fe913c3bd15ae0075a | 98b1fb9ff15ef717a1a62068753df96ed17ce76556efe74a9cf3284d81bcf765 | aa5a1ba43ae8 | approve | 0 | 0 | 0 | 0 |  |
| 4 | plan | check | 61a3469722cd41a7c98a787d1ab0398e3e9b9ae6 | bf3909173c5e0c5b89143e2d7e6c1f1cf0ba493f6cd91e48069fe7e9ae5a165f | aa5a1ba43ae8 | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/performance-targets/spec.md","Scenario: The job gives results again"],"the issue `SLO run failed: bench` is open and the report gets a results file for `bench`"] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  | severity? should-fix 0.62 | The report cannot find the results files. Two jobs each upload an artifact, and the download action by default puts each artifact into its own sub-directory, while report reads only *.json directly in the results directory. Every job then counts as failed each night. D6 names neither the artifact names nor merge-multiple. The one download step in the repository that D6 points to fetches a single artifact by name, so it does not show the problem. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/performance-targets/spec.md","Requirement: A gating test sets no upper limit on elapsed wall-clock time"],"The lint SHALL report an assertion or a failing branch that puts an upper limit on a wall-clock duration that `time.Since` or the `Sub` method of `time.Time` gave"] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  | severity? should-fix 0.75 | Rule 5 of the analyzer reports a comparison only when it is itself the argument of True. An upper limit inside a compound condition (`gap >= a && gap <= b`) is not reported, and the tree already holds two such limits on a duration from Sub, one of 200 ms. The requirement says the lint reports them. Rule 6 has the same gap for an `if` condition with && or \|\|. |
| R-3 | 1 | 1 | should-fix | in-change | next-change | ["artifact",["design.md","D8: The lint `wallclocklimit` and the written rule"],"Issue 5290 lists 11 unit sites, and 4 integration sites are added to it"] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | The tree is not clean for the lint after the listed sites are fixed. The rules of D8 report 15 unit sites at head, and D8 counts 11. Two are deadline checks that call Sub on a future deadline (deadline_reader_test.go:61, gateway_handler_test.go:2759), which measure no elapsed time. One is the alias p99 test, whose removal is only on the unmerged branch of issue 5289, and D8 waits for 5290 alone. Tasks 8.2 and 8.4 then fail, and no nolint is allowed. |
| R-4 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: The registry file"],"Each policy limit is the row of `.benchmarks/baseline.txt` times 1.1, which is the limit that the old script enforced."] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | The source of the seven policy rows does not state their limits, and the row for condition evaluation is looser than its source. Decision 23 asks for under 1 ms, and the row passes up to 1.1 ms. A median of 1.05 ms is a pass against a missed target. After baseline.txt is deleted, nothing says where 220000 comes from, and the issue of a miss sends the reader to a document without that number. |
| R-5 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D2: The script `scripts/slo.py`"],"A command that fails, or a file that is missing, gives no value for any metric row. A value that is not a number is ignored."] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | D2 says that a missing measurements file and a value that is not a number give no value, and no planned case covers either. An empty or cut file raises JSONDecodeError, which is a ValueError, so main returns 2 with no table and no results file, where the requirement asks for not-measured. An empty file is what remains if the temporary path is made with mkstemp and the command writes nothing. |
| R-6 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D8: The lint `wallclocklimit` and the written rule"],"Its acceptance is a clean `mise run lint` with no `//nolint:wallclocklimit` in the tree. Issue 5290 lists 11 unit sites"] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | D8 needs a clean lint with no nolint after issue 5290 closes, and counts 11 unit and 4 integration sites. The tree holds four more upper limits on a duration from Sub, in three test files that neither the issue nor the design lists. The two telnet ones match rule 3, so task 8.2 fails on them, and no task clears any of the four. |
| R-7 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: The workflows"],"Each uploads `slo-results` with `actions/upload-artifact` under `if: always()`"] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  | severity? blocker 0.65 | The hand-off of the results files between jobs is not specified, and the plain form breaks the report. upload-artifact v7 refuses a second artifact of one name in a run, and download-artifact v8 without merge-multiple puts each of several artifacts in its own subdirectory. The report reads `*.json` in the directory itself, so it finds no file and opens `SLO run failed` for each job while the run stays green. Task 4.1 checks syntax only, and the conclusion that task 9.1 reads is `success` in this state. |
| R-8 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: The workflows"],"`mise run slo -- run bench --out slo-results/bench.json`"] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  | severity? blocker 0.80 | The workflow passes `--out slo-results/bench.json`, and no step of D6 and no contract of D2 creates the directory. A plain write then raises FileNotFoundError in every job, no results file exists, and the workflow is red each night. A test that writes to a file directly under tmp_path does not show it. |
| R-9 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/performance-targets/spec.md","Requirement: A row with no value counts as a miss"],"THEN the check SHALL record the result `not-measured` for it and SHALL treat the row as missed"] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | No planned test runs check with a blocking row that is not-measured. Task 1.3 stops at the result word, and task 1.4 tests a miss. A check that tests `result == "miss"` passes every planned test and ends with success when a blocking benchmark is gone, which is the case I2 and I3 exist for. |
| R-10 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D4: The report"],"If the result of a blocking row is not `pass`, or the row has no result in any file, the row is missed."] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | No planned test of plan passes a results file that holds a blocking row with the result not-measured. The planned cases are a miss, a pass, a waived row and a file that is absent. A plan that tests only for `miss` closes the open issue of a blocking target whose benchmark is gone, against I5. |
| R-11 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/performance-targets/spec.md","Requirement: A failed or stale nightly run stops the release tag"],"WHILE the latest finished run of the nightly workflow on `main` did not succeed"] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | The release rule holds only through the filters `--branch main`, `--status completed` and `--workflow`, and no planned test fails without them. The gh substitute is to answer every nightly run list with state["nightly"], and the tests of task 5.1 replace release.run with a fixed answer. If a filter is lost, a green run of a feature branch gives the tag and all tests pass. |
| R-12 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D7: The release rule"],"require(age <= NIGHTLY_MAX_AGE, f\\"Nightly SLO run is older than 3 days: {latest['url']}\\")"] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | The release rule turns at exactly 3 days, and the planned cases are a fresh run and a run of 4 days. Neither passes the edge, so `<` for `<=`, or a comparison of `age.days`, which accepts a run of 3 days and 23 hours, passes every test. |
| R-13 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D2: The script `scripts/slo.py`"],"`plan(rows: list[dict], files: list[dict], issues: list[dict]) -> list[tuple]`"] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | The body that plan returns must hold the link of the run, and plan gets only rows, files and issues, so it cannot know the link. Task 2.1 compares the operations of plan, so no planned assertion covers the link, which three scenarios name. |
| R-14 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","Reuse"],"`gorules/analyzers/wallclocklimit/wallclocklimit.go` (new) follows `gorules/analyzers/noremoteclockcompare/noremoteclockcompare.go`."] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | D8 models wallclocklimit on noremoteclockcompare, which hand-rolls its time.Since and time.Time method resolution. The plan does not name the shared holomushlint helpers IsCallToFQSym and IsCallToMethod, so the new analyzer would add another copy of that type resolution. |
| R-15 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D2: The script `scripts/slo.py`"],"Constants: `REPO = \\"holomush/holomush\\"`, `LABEL = \\"slo-miss\\"`."] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  | severity? suggestion 0.62 | slo.py declares its own REPO constant and its own gh subprocess wrapper, although release.py already has REPO and run(). release-pr.sh and tracking-audit/audit.py hold the repository name too. |
| R-16 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","Goals / Non-Goals"],"A second place for a limit in a test, a workflow or a k6 script."] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | The registry states policy limits that engine_bench_test.go comments already state with other values (SinglePolicyEvaluation <10us against 220000 ns/op). No task removes the comments, so a second, contradicting limit stays in a test. |
| R-17 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D7: The release rule"],"NIGHTLY_MAX_AGE = timedelta(days=3)"] | fixed | 522ae5f41cb5a0f8d79298365998b5a337c9f304 | 1 |  |  | The D7 code writes the age limit twice, in NIGHTLY_MAX_AGE and as the literal '3 days' in the refusal message. A change of the constant leaves a wrong message. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/slo-verification-suite/.openspec.yaml | 4e66a22b4f52798b41bc1454e5c358fb70d3b16e |  |
| openspec/changes/slo-verification-suite/clarify.md | c3828e2cc57e7e029acc58512bbbd7dafec03399 |  |
| openspec/changes/slo-verification-suite/design.md | 110697d5603a3562c98b7f3c143d7542f499ee68 |  |
| openspec/changes/slo-verification-suite/explore.md | b82684f3cfc90c1f3e1279011d77662ecec6581a |  |
| openspec/changes/slo-verification-suite/proposal.md | 54345aafe4376cee4494a853e588a3f89394ca76 |  |
| openspec/changes/slo-verification-suite/specs/performance-targets/spec.md | 25edf6a617da03afc30d8288f1a77cf3eb05112b |  |
| openspec/changes/slo-verification-suite/tasks.md | sha256:25e4b95734532193447c79354a0c632c9afface3f04daeeb6523efbf891155ed |  |
