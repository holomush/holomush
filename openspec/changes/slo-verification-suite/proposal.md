# Proposal

## Why

The performance targets of the project are spread over specs and tests, and each one is enforced in a different place or in none. A unit test with a wall-clock limit turned `main` red on a busy runner ([#5289](https://github.com/holomush/holomush/issues/5289)), the benchmark check covers one package and runs only by hand, and the nightly soak failed on each of the last 8 nights with nobody told ([#5056](https://github.com/holomush/holomush/issues/5056), [#4741](https://github.com/holomush/holomush/issues/4741)). Issue [#5291](https://github.com/holomush/holomush/issues/5291) tracks this change.

## What Changes

- Add `docs/architecture/performance-targets.yaml`. It is the only place where the limit of a performance target is written. It holds only targets that a nightly job measures. Each row is `blocking` or `report-only`.
- Add `scripts/slo.py`. It runs the benchmarks of a job, or reads the measurements file that a command wrote, compares each value with the limit of its row, and fails on a missed blocking row. It also opens, updates and closes one GitHub issue per missed blocking row.
- Add the workflow `slo-nightly.yml` at 06:00 UTC with a benchmark job, a soak job and a report job. The soak job moves there from `nightly-soak.yml`.
- Change the soak test so that it writes audit lag p99, heap growth and goroutine growth to the measurements file. It keeps its correctness assertions and loses its two limits. Audit lag p99 gets its first check.
- Stop a release at the tag while the latest finished nightly run on `main` failed or is older than 3 days. The check on the release pull request shows the same result as an early warning.
- Add the Go analyzer `wallclocklimit`, which reports an upper limit on an elapsed wall-clock time in a unit or integration test. This part starts after [#5290](https://github.com/holomush/holomush/issues/5290) closes.
- Connect the unbuilt k6 load tests ([#5132](https://github.com/holomush/holomush/issues/5132)) to the suite: k6 measures and writes the measurements file, and the registry judges. Rewrite INV-TELEMETRY-4 and INV-TELEMETRY-5 to say so.
- **BREAKING** Delete `.github/workflows/benchmark-check.yml`, `scripts/check-benchmark-regression.sh` and `.benchmarks/baseline.txt`. `mise run slo -- run bench` replaces the manual benchmark check.

Not in this change:

- The fix of the audit projection throughput (#5056) and the fixes of the existing wall-clock limits in tests (#5290).
- Any part of the k6 load tests (#5132), and any registry row for a target that nothing measures yet.
- A history or trend view of results, and a benchmark gate on pull requests.
- A failure report for the race and quarantine jobs of `nightly-soak.yml`.
- A lint of the registry, and any test that reads the registry, a workflow file or a document.
- A lint for the E2E lane. Issue #5291 asks for one, and this change gives the Playwright and vitest files the written rule only. The Go analyzer cannot read them.
- The step that makes `Issue Gate` a required check ([#4895](https://github.com/holomush/holomush/issues/4895)).

## Capabilities

### New Capabilities

- `performance-targets`: the registry of performance targets, the nightly check of each target, the report of a miss, the release rule for a failed nightly run, and the rule that keeps wall-clock limits out of the gating test lanes.

### Modified Capabilities

## Impact

- New: `docs/architecture/performance-targets.yaml`, `scripts/slo.py`, `scripts/tests/test_slo.py`, `.github/workflows/slo-nightly.yml`, `gorules/analyzers/wallclocklimit/`, the mise task `slo`, and a contributor page for performance targets.
- Changed: `scripts/release.py`, `scripts/release-pr.sh`, `.github/workflows/release-pr.yaml`, `.github/workflows/issue-gate.yaml`, `.github/workflows/nightly-soak.yml`, `test/integration/eventbus_e2e/soak_test.go`, the comments of `internal/access/policy/engine_bench_test.go`, `mise.toml`, `.golangci.yaml`, `gorules/plugin.go`, `docs/architecture/invariants.yaml`, `.claude/rules/testing.md`, and the release guide.
- Removed: `.github/workflows/benchmark-check.yml`, `scripts/check-benchmark-regression.sh`, `.benchmarks/baseline.txt`.
- No product code changes. No new dependency: the script uses the Python standard library, `yq`, `gh` and `mise`, which the repository already pins.
- A release needs a finished nightly run. After the merge, the first run of `slo-nightly.yml` is started by hand.
- Pull request 5292 moved the alias target into the old benchmark check. This change deletes that check, and the registry holds the same four alias limits.

The acceptance command runs the tests of the script and of the analyzer, the lint with the new analyzer, and one real benchmark job:

```bash
mise run test:scripts && mise run test:gorules && mise run lint && mise run slo -- run bench
```
