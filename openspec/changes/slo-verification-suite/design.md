# Design

## Context

See proposal.md for the reason of the change. The state of the tree that shapes the design:

- `scripts/check-benchmark-regression.sh` runs `mise run test:bench` for one package and compares the mean with 110% of a row in `.benchmarks/baseline.txt`. `.github/workflows/benchmark-check.yml` starts it only by hand.
- `test/integration/eventbus_e2e/soak_test.go` holds its own limits for heap growth and goroutine count, and does not measure audit lag. `.github/workflows/nightly-soak.yml` runs it and reports a failure to nobody.
- `python3 scripts/release.py reviewed` accepts the merged release pull request, and then `scripts/release-pr.sh plan` asks for the release tag. The check `Issue Gate` runs `python3 scripts/release.py eligible` on the release pull request, and it is not a required check (issue 4895).
- `scripts/release.py` reads YAML with `yq -o=json` and has no package dependency. `scripts/tests/support.py` holds a `gh` substitute for the release tests.
- The accepted design for the k6 load tests (`docs/superpowers/specs/2026-05-28-load-perf-testing-harness-design.md`) lets k6 thresholds decide and keeps limits in `.benchmarks/load-baseline.json`. Nothing of it is built.

Constraints from the operator:

- The suite runs nightly.
- It owns timing targets and not test races.
- The registry holds no row that nothing runs.
- No test reads the registry, a workflow file or a document.

## Goals / Non-Goals

**Goals:**

- One file holds every limit, and every row of it runs each night.
- The script stays small: it starts commands, compares numbers and calls `gh`.
- A tool that measures, such as the soak test or k6, needs no knowledge of limits, states or issues.
- With a red or missing nightly result, a release cannot get its tag.

**Non-Goals:**

- A general check engine with kinds, plug-ins or a results database.
- A comparison with an earlier run. Each row has a fixed limit.
- A second place for a limit in a test, a workflow or a k6 script.

## Decisions

### D1: The registry file

`docs/architecture/performance-targets.yaml` holds one top-level key `targets`, a list of rows:

```yaml
targets:
  - id: policy.single-policy-evaluation
    summary: Policy evaluation with one policy
    source: docs/specs/decisions/epic7/general/023-performance-targets.md
    limit: 200000
    unit: ns/op
    state: report-only
    tracking: 5291
    job: bench
    bench:
      package: ./internal/access/policy/
      name: BenchmarkSinglePolicyEvaluation
  - id: event-log.audit-lag-p99
    summary: Audit projection lag p99 in the soak
    source: docs/superpowers/specs/2026-04-18-jetstream-event-log-design.md
    limit: 5
    unit: seconds
    state: report-only
    tracking: 5056
    job: soak
    metric: audit_lag_p99_seconds
```

Fields: `id` (lower-case letters, digits, `.` and `-`), `summary`, `source`, `limit` (number above 0), `unit` (text for display), `state` (`blocking` or `report-only`), `job`, and exactly one of `bench` (with `package` and `name`) or `metric`. `tracking` is an issue number. It is required for a `report-only` row and optional for a `blocking` row. Every limit is an upper limit: a value at or under it passes.

The first rows, all `report-only`:

| id | limit | unit | job | bench name or metric | tracking |
| --- | --- | --- | --- | --- | --- |
| `policy.single-policy-evaluation` | 200000 | ns/op | bench | `BenchmarkSinglePolicyEvaluation` | 5291 |
| `policy.condition-evaluation` | 1000000 | ns/op | bench | `BenchmarkConditionEvaluation` | 5291 |
| `policy.fifty-policy-evaluation` | 200000 | ns/op | bench | `BenchmarkFiftyPolicyEvaluation` | 5291 |
| `policy.attribute-resolution` | 200000 | ns/op | bench | `BenchmarkAttributeResolution` | 5291 |
| `policy.worst-case-nested-if` | 25000000 | ns/op | bench | `BenchmarkWorstCase_NestedIf` | 5291 |
| `policy.worst-case-all-policies-match` | 10000000 | ns/op | bench | `BenchmarkWorstCase_AllPoliciesMatch` | 5291 |
| `policy.evaluate-end-to-end` | 1000000 | ns/op | bench | `BenchmarkEvaluateEndToEnd` | 5291 |
| `command.alias-resolve.system-alias` | 1000 | ns/op | bench | `BenchmarkAliasCache_Resolve/system_alias` | 5291 |
| `command.alias-resolve.player-alias` | 1000 | ns/op | bench | `BenchmarkAliasCache_Resolve/player_alias` | 5291 |
| `command.alias-resolve.registered-command` | 1000 | ns/op | bench | `BenchmarkAliasCache_Resolve/registered_command` | 5291 |
| `command.alias-resolve.no-match` | 1000 | ns/op | bench | `BenchmarkAliasCache_Resolve/no_match` | 5291 |
| `event-log.audit-lag-p99` | 5 | seconds | soak | `audit_lag_p99_seconds` | 5056 |
| `event-log.soak-heap-growth` | 52428800 | bytes | soak | `heap_growth_bytes` | 5056 |
| `event-log.soak-goroutine-growth` | 50 | count | soak | `goroutine_growth` | 5056 |

The policy rows use the package `./internal/access/policy/` and the source `docs/specs/decisions/epic7/general/023-performance-targets.md`. Each policy limit is the number of its row in `.benchmarks/baseline.txt`, which that file calls the maximum acceptable value. The old script added 10% on top, and the registry does not, so the condition row is the 1 ms of the source. The source states no number for the single, fifty, worst-case and end-to-end rows, and for those the registry row is the statement of the target. `internal/access/policy/engine_bench_test.go` holds a second set of targets in its comments (lines 14-20 and the `Target:` line above each benchmark), and three of them differ from the enforced values. The change replaces those comments with one line that names the registry, so that no limit stays in the test file. The alias rows use the package `./internal/command/` and the source `docs/specs/2026-02-02-commands-behaviors-design.md`, which states the target of 1 µs. The soak rows use the source `docs/superpowers/specs/2026-04-18-jetstream-event-log-design.md`.

Alternatives:

- A new scope in `docs/architecture/invariants.yaml`. Its schema has no number, unit or state, and its tooling is a renderer and a meta-test that this change does not want.
- More rows in `.benchmarks/baseline.txt`. That file has no state and no source, and it holds benchmarks only.

Enforced by: the loader of D2, which runs each night and in each local run. There is no lint of the file.

### D2: The script `scripts/slo.py`

One Python module with the standard library only, in the style of `scripts/release.py`. Its functions:

| Function | Contract |
| --- | --- |
| `load(path=REGISTRY) -> list[dict]` | Reads the file with `yq -o=json . <path>`. Raises `ValueError` that names the id for each defect that the requirement "The registry is the only source of a limit" lists. `REGISTRY` is `Path("docs/architecture/performance-targets.yaml")`. |
| `bench_values(output: str) -> dict[str, float]` | Reads `go test -bench` output. For each line `Benchmark<name>[-<procs>] <iterations> <value> ns/op` it collects the value under the printed name. It returns the median per name, from `statistics.median`. |
| `bench_value(values: dict[str, float], name: str) -> float \| None` | Returns the value of `name`, or of the one printed name that is `name` plus `-<digits>`. With no such name it returns `None`. |
| `measure(rows: list[dict], command: list[str]) -> dict[str, float]` | For each distinct `bench.package` it runs `mise run test:bench` with `BENCH_PACKAGE=<package>`, `BENCH_COUNT=5` and `BENCH_TIME=1s`, and reads the output with `bench_values`. A run that ends with a failure status gives no value for the rows of that package, whatever it printed. If a row has a `metric`, it runs `command` with `SLO_MEASUREMENTS_FILE` set to a path in a new temporary directory, so no file exists before the command writes one. It then reads the file. A command that fails gives no value for any metric row. A file that is missing, empty, not JSON or not a JSON object also gives no value, and raises nothing. A value is used only if it is an `int` or a `float` and not a `bool`. The result maps a row id to its value. |
| `judge(rows: list[dict], values: dict[str, float]) -> list[dict]` | Returns one result per row with the keys `id`, `job`, `limit`, `unit`, `state`, `tracking`, `value` and `result`. With a value at or under the limit, `result` is `pass`. With a value above the limit, it is `miss`. With no value, it is `not-measured`. |
| `table(results: list[dict]) -> str` | A Markdown table with one line per result: target, limit, value, state and result. For a row with a tracking issue, the line also shows `#<tracking>`. |
| `check(job: str, command: list[str], out: Path \| None) -> int` | Loads the registry, takes the rows of `job`, measures, judges and prints the table. If `GITHUB_STEP_SUMMARY` is set, it appends the table to that file. If `out` is given, it creates the parent directory of `out` and writes `{"job": job, "results": [...]}` to it. If a `blocking` result is not `pass`, it returns 1. In each other case it returns 0. If no row names `job`, or a row has a `metric` and `command` is empty, it raises `ValueError`. |
| `plan(rows: list[dict], files: list[dict], issues: list[dict], run_url: str) -> list[tuple]` | Pure. `files` are the parsed results files, and `issues` are the open issues with the label, as `{"number", "title"}`. It returns the operations in order: `("create", title, body)`, `("comment", number, body)` and `("close", number, body)`. Each body holds `run_url`. The rules are in D4. |
| `report(results: Path, run_url: str, assignee: str) -> int` | Reads each `*.json` under the directory `results`, in sub-directories too (a missing directory is an empty list), reads the open issues with `gh`, calls `plan`, and runs each operation with `gh`. Returns 0. A failed `gh` call raises `subprocess.CalledProcessError`. |
| `run` and `REPO` | Imported from `scripts/release.py`, which is in the same directory. `report` calls `run("gh", ...)`, so the script holds no second copy of the repository name or of the `gh` call. |
| `sh(args: list[str], env: dict[str, str], capture: bool) -> subprocess.CompletedProcess` | `subprocess.run(args, env={**os.environ, **env}, text=True, capture_output=capture, check=False)`. The one place that starts a measuring command. `measure` calls it with `capture=True` for a benchmark run and with `capture=False` for the command of a job. |
| `main(argv: list[str]) -> int` | Sub-commands `run <job> [--out <file>] [-- <command>...]` and `report --results <dir> --run-url <url> [--assignee <login>]`. A `ValueError` prints its message and returns 2. |

Constant: `LABEL = "slo-miss"`.

The mise task `slo` in `mise.toml` runs `python3 scripts/slo.py`, so a person runs `mise run slo -- run bench`.

Why Python: the house rule puts scripts in Python, and nothing in the check needs a compiled tool. Why `mise run test:bench` and not a new `go test` line: the task exists and takes the package, the count and the time from the environment.

Enforced by: `scripts/tests/test_slo.py`. Each test replaces `slo.sh` and `slo.run` with `monkeypatch`, so no test starts a benchmark or calls GitHub.

### D3: The measurements file is the contract for every measuring tool

A job gives the script a command. The script sets `SLO_MEASUREMENTS_FILE`, runs the command, and reads one JSON object of names and numbers from that file. The command knows nothing about limits.

The soak test is the first writer (D5). The k6 load tests are the second. Their script exports a `handleSummary(data)` function that writes `{"say_broadcast_p99_ms": data.metrics.say_broadcast.values["p(99)"], ...}` to the path in `__ENV.SLO_MEASUREMENTS_FILE`, and sets `summaryTrendStats` so that `p(99)` is among the values. Their targets become rows with a new `job` name and a `metric`. They join `.github/workflows/slo-nightly.yml` as one more job with `needs: [soak]`, so they do not share a runner hour with the soak and the release rule reads one workflow. No code of this change is specific to k6.

This replaces two statements of the load test design, which the change rewrites in `docs/architecture/invariants.yaml` and regenerates into `docs/architecture/invariants.md`:

- INV-TELEMETRY-4 becomes: "Load pass/fail verdict is the exit status of the performance target check over the measurements that k6 wrote, never a substring match on k6 output."
- INV-TELEMETRY-5 becomes: "A load SLO limit is written only in docs/architecture/performance-targets.yaml. The k6 scripts and workflows hold no limit."

Both stay `binding: pending`. Other statements of the old contract get a short note that points to the contributor page of D8, and no rewrite, because those documents are history: `docs/superpowers/specs/2026-05-28-load-perf-testing-harness-design.md` (sections 4, 7, 8 and 10, lines 139-140, 233-235, 242 and 276-284), and `docs/superpowers/plans/2026-05-28-load-perf-testing-harness.md` (lines 35, 662-717 and 1039-1050). `docs/adr/holomush-evggu-use-k6-custom-xk6-binary-full-system-load-testing.md` (line 27) names k6 thresholds as a reason for k6. It is a dated decision and stays as written, and a new decision record states the seam. Issue 5132 gets a comment with the same content. No code comment and no meta-test states the old contract, because nothing of the load tests is built (`rg -n 'load-baseline' --type go` gives no hit).

Alternative: the script exports the limits as k6 thresholds and k6 decides. Then a k6 target cannot be `report-only`, and the script needs code for k6.

Enforced by: review of the load test change, and the test of `measure` and `judge` on a measurements file.

### D4: The report

`plan` works on three inputs: the registry rows, the results files of the run, and the open issues with the label `slo-miss`.

1. If a row names a job and no results file has that job, the job is failed.
2. If the result of a blocking row is not `pass`, or the row has no result in any file, the row is missed.
3. The wanted titles are `SLO missed: <id>` for each missed blocking row, and `SLO run failed: <job>` for each failed job.
4. For a wanted title with an open issue: `("comment", number, body)`. With none: `("create", title, body)`. With two open issues of one title, the lower number gets the comment.
5. For an open issue whose title starts with `SLO missed: ` or `SLO run failed: ` and is not wanted: `("close", number, body)`.

The body of a target issue holds the limit, the value or `not measured`, the source and `run_url`. The body of a job issue and of each comment holds `run_url` too. `report` runs these commands in order, each with `-R holomush/holomush`:

- `gh label create slo-miss --force --color B60205 --description "A missed performance target"`
- `gh issue list --label slo-miss --state open --limit 200 --json number,title`
- For a create: `gh issue create --title <t> --body <b> --label bug --label priority::high --label slo-miss`. If the login is not empty, the call also has `--assignee <login>`.
- For a comment: `gh issue comment <n> --body <b>`.
- For a close: the comment call, then `gh issue close <n>`.

A report-only miss opens no issue. It is in the table of the job.

Alternative: a published action that opens an issue on a failed run. It gives one issue per run or per workflow, with no close on a pass, and it is one more pinned action.

Enforced by: the tests of `plan` and `report` in `scripts/tests/test_slo.py`.

### D5: The soak test measures and holds no limit

In `test/integration/eventbus_e2e/soak_test.go`, after `hostSub.AwaitDrained(suiteT, 60*time.Second)` and the row parity assertion, the spec measures and writes. The two limit assertions (`BeNumerically("<", baselineRoutines+50)` and `BeNumerically("<", int64(50*1024*1024))`) are removed. The publish count, failed publish and row parity assertions stay. Two helpers are added to the same file:

```go
// dbClockSkew returns the Postgres clock minus the local clock.
func dbClockSkew(ctx context.Context, pool *pgxpool.Pool) time.Duration

// writeMeasurements writes the values as one JSON object to the path in
// SLO_MEASUREMENTS_FILE. Without that variable it prints them to GinkgoWriter.
func writeMeasurements(values map[string]float64)
```

`dbClockSkew` reads `time.Now()` before and after `SELECT (EXTRACT(EPOCH FROM clock_timestamp()) * 1e9)::BIGINT`, and returns the database value minus the midpoint of the two local readings. The lag query is `SELECT percentile_cont(0.99) WITHIN GROUP (ORDER BY inserted_at - "timestamp") FROM events_audit`, scanned into a `float64` of nanoseconds. `inserted_at` is the database clock and `timestamp` is the clock of the test process, so the spec writes:

- `audit_lag_p99_seconds`: the query value minus the skew, in seconds.
- `heap_growth_bytes`: `memAfter.HeapAlloc - memBefore.HeapAlloc`, as today.
- `goroutine_growth`: the spec calls `runtime.GC()` and then takes `runtime.NumGoroutine()` minus `baselineRoutines`, as today.

The header comment of the file names `.github/workflows/slo-nightly.yml` and the registry in place of the limits. The `It` title becomes `maintains row parity and records its measurements`.

While issue 5056 is open the soak cannot drain, so the command fails, the three rows are `not-measured`, and they are `report-only` with the tracking issue 5056. The pull request that closes 5056 sets them to `blocking`.

No test covers the two helpers: a test of them is a test of a test helper. With issue 5056 closed, the first run of the soak job shows the three values in the job summary.

Enforced by: review, and the nightly run.

### D6: The workflows

`.github/workflows/slo-nightly.yml` (new), with the name `SLO Nightly`, `on: schedule` at `0 6 * * *` and `workflow_dispatch`, and `permissions: contents: read`:

| Job | Runner | Step that checks |
| --- | --- | --- |
| `bench` | `namespace-profile-linux-amd64-4x8` | `mise run slo -- run bench --out slo-results/bench.json` |
| `soak` | `namespace-profile-linux-amd64-8x16` | `mise run slo -- run soak --out slo-results/soak.json -- mise run soak:eventbus` |
| `report` | `namespace-profile-linux-amd64-2x4` | `mise run slo -- report --results slo-results --run-url "$RUN_URL" --assignee "$SLO_ASSIGNEE"` |

`bench` and `soak` use the checkout, setup and cache steps that the `soak` job of `.github/workflows/nightly-soak.yml` uses today, and `soak` keeps the Testcontainers Cloud step. Each uploads the directory `slo-results` with `actions/upload-artifact` under `if: always()`, with the pin that `.github/workflows/ci.yaml` uses. The artifact names are `slo-bench` and `slo-soak`, because one run cannot hold two artifacts of one name. `report` has `needs: [bench, soak]`, the condition `${{ !cancelled() && github.ref == 'refs/heads/main' }}` and the job permission `issues: write`. It downloads with `actions/download-artifact` at the pin of `.github/workflows/release.yaml`, with `pattern: slo-*`, `path: slo-results` and `merge-multiple: true`. `report` reads sub-directories too (D2), so the layout of the download cannot hide a file. It gets `GH_TOKEN` from `github.token`, `RUN_URL` from the run, and `SLO_ASSIGNEE` from the repository variable of that name. The workflow has `concurrency` with the group `slo-nightly` and `cancel-in-progress: false`, so two runs never report at once. A run that a person starts on another branch measures and reports nothing to GitHub.

The workflow is red in three cases: a measuring job has a blocking miss, a job breaks, or the report fails.

`.github/workflows/nightly-soak.yml` loses the job `soak`. Its `name` becomes `Nightly Race and Quarantine`, and its header comment describes the two jobs that stay. The file keeps its path, because `site/src/content/docs/contributing/how-to/quarantine.md` and the history documents name it.

`.github/workflows/benchmark-check.yml`, `scripts/check-benchmark-regression.sh` and `.benchmarks/baseline.txt` are deleted. No other workflow, task or test reads them (`rg -n 'check-benchmark-regression|benchmarks/baseline|benchmark-check' .github mise.toml scripts test` gives only the three files themselves).

Enforced by: `mise run lint:actions` for the syntax, and the first run by hand after the merge. No test reads a workflow file.

### D7: The release rule

`scripts/release.py` gets:

```python
NIGHTLY = "slo-nightly.yml"
NIGHTLY_MAX_AGE = timedelta(days=3)


def nightly(now=None):
    runs = json.loads(
        run("gh", "run", "list", "-R", REPO, "--workflow", NIGHTLY, "--branch", "main",
            "--status", "completed", "--limit", "1", "--json", "conclusion,updatedAt,url")
    )
    require(runs, "No finished nightly SLO run on main")
    latest = runs[0]
    require(latest["conclusion"] == "success", f"Nightly SLO run failed: {latest['url']}")
    age = (now or datetime.now(timezone.utc)) - datetime.fromisoformat(latest["updatedAt"])
    require(
        age <= NIGHTLY_MAX_AGE,
        f"Nightly SLO run is older than {NIGHTLY_MAX_AGE.days} days: {latest['url']}",
    )
```

`"nightly": nightly` joins the table in `main`. `eligible()` calls `nightly()` as its last statement. `gh run list` gives the newest run first, and a run on `main` that a person started is a run of the same workflow and branch, so it counts.

`scripts/release-pr.sh plan` runs `python3 scripts/release.py nightly` inside the branch `if ! git show-ref --verify --quiet "refs/tags/$tag"`, before the `printf` that writes `operation=tag`. Under `set -e` a refusal ends the plan with the message of `nightly` and writes no operation.

`.github/workflows/release-pr.yaml` adds `SLO Nightly` to `workflow_run.workflows`. Its job condition already takes a `workflow_run` only with the conclusion `success`, so a green nightly run starts the plan and a waiting tag is made. The plan step already has `actions: read`.

`.github/workflows/issue-gate.yaml` adds `actions: read` to its `permissions`, because `eligible` now lists runs.

The `gh` substitute in `scripts/tests/support.py` answers a `run list` whose `--workflow` is `slo-nightly.yml` from the list `state["nightly"]`. Each entry holds `headBranch`, `status`, `conclusion`, `updatedAt` and `url`. The substitute returns the entries whose `headBranch` equals `--branch` and whose `status` equals `--status`, and at most `--limit` of them, so a test fails if the rule loses a filter. The fixture `flow` of `scripts/tests/test_release_pr.py` gives each state one fresh successful run on `main` by default, so the tests that exist keep their meaning.

Relation to the change `harden-release-and-deployment`: its capability `release-integrity` owns who may authorize a tag. This rule adds one more condition before the tag and changes none of its requirements, so it lives in the capability of this change.

Alternatives:

- The pull request check alone. It is not required, so it stops nothing.
- A refusal to propose the release pull request. An open one can still be merged and tagged.

Enforced by: tests of `nightly` and `eligible` in `scripts/tests/test_release.py`, and of the plan in `scripts/tests/test_release_pr.py`.

### D8: The lint `wallclocklimit` and the written rule

A new analyzer package `gorules/analyzers/wallclocklimit` with the files `plugin.go`, `wallclocklimit.go` and `wallclocklimit_test.go`, in the layout of `gorules/analyzers/noremoteclockcompare`. It exports `var Analyzer *analysis.Analyzer` with the name `wallclocklimit` and the load mode `register.LoadModeTypesInfo`. It resolves calls with the shared helpers `IsCallToFQSym` and `IsCallToMethod` of `gorules/analyzers/internal/holomushlint/ast.go`, as `gorules/analyzers/ulidmakeforbidden/ulidmakeforbidden.go` does, and adds no resolution code of its own. `gorules/plugin.go` gets its blank import. `.golangci.yaml` gets `wallclocklimit` in `linters.enable` and an entry in `linters.settings.custom` with `type: module`. No exclusion rule names it, so it runs on `_test.go` files.

The analysis, per file whose name ends in `_test.go`, and per function declaration with the function literals inside it:

1. These expressions are elapsed: a call of `time.Since` (`holomushlint.IsCallToFQSym(pass, call, "time", "Since")`), a call of the method `Sub` of `time.Time` (`holomushlint.IsCallToMethod(pass, call, "time", "Time", "Sub")`), a call of the method `Nanoseconds`, `Microseconds`, `Milliseconds` or `Seconds` on an elapsed expression, a conversion, a parenthesis or an arithmetic expression that holds an elapsed expression, an identifier of a tainted variable, or an index of a tainted variable.
2. These variables are tainted: a variable that gets an elapsed expression by assignment, a variable that gets one through `append`, and a variable with an element that gets one by assignment. The pass repeats to a fixed point.
3. It reports a call of `Less`, `LessOrEqual`, `Lessf` or `LessOrEqualf` of `github.com/stretchr/testify/assert` or `github.com/stretchr/testify/require` (package function or method) whose first compared value is elapsed, and a call of `Greater`, `GreaterOrEqual`, `Greaterf` or `GreaterOrEqualf` whose second compared value is elapsed.
4. For a `To` or `Should` call on `Expect(<elapsed>)`, it reports an argument that is a call of `BeNumerically` of `github.com/onsi/gomega` with the first argument `"<"` or `"<="`.
5. It reports a comparison `<elapsed> < x`, `<elapsed> <= x`, `x > <elapsed>` or `x >= <elapsed>` in an argument of `True` or `Truef` of the two testify packages. The comparison can be the argument itself or an operand inside it, at any depth of `&&`, `||`, `!` and parentheses.
6. It reports a comparison `<elapsed> > x`, `<elapsed> >= x`, `x < <elapsed>` or `x <= <elapsed>` in the condition of an `if`, as the condition itself or as an operand at any depth of `&&`, `||`, `!` and parentheses, when the body calls `Error`, `Errorf`, `Fatal`, `Fatalf`, `Fail` or `FailNow` on a `testing.TB`, or `Fail` of `github.com/onsi/ginkgo/v2`.
7. It skips each function literal that is an argument of `Test` of `testing/synctest`.

The message is `upper limit on elapsed wall-clock time in a test; use a fake clock, or register a performance target in docs/architecture/performance-targets.yaml`.

The test data follows the other analyzers: `testdata/src/example.com/positive/positive_test.go` and `testdata/src/example.com/negative/negative_test.go`, with minimal stand-ins for the testify and gomega packages under `testdata/src/github.com/`, as `gorules/analyzers/ulidmakeforbidden/testdata/src/github.com` does.

`mise run lint:go` runs `./bin/custom-gcl run` today, which does not compile files with the `integration` build tag. Its `run` gets a second line: `./bin/custom-gcl run --build-tags=integration --enable-only=wallclocklimit`.

The rule itself goes into `.claude/rules/testing.md` and into the new page `site/src/content/docs/contributing/how-to/performance-targets.md`: a test of the unit, integration or E2E lane sets no upper limit on elapsed wall-clock time, and a performance target is a row of the registry. Playwright has no such site today (`rg -n 'toBeLessThan' web/e2e web/src` gives no elapsed-time hit), so review alone enforces the rule there.

This part starts when the tree holds no site that the analyzer reports. Its acceptance is a clean `mise run lint` with no `//nolint:wallclocklimit` in the tree. The known sites at this commit, by owner:

- Issue 5290 lists 11 unit sites.
- Four integration sites, added to issue 5290: `internal/admin/approval/repo_integration_test.go:290`, `test/integration/plugin/lua_resource_limits_integration_test.go:56`, `test/integration/plugin/lua_resource_limits_integration_test.go:69` and `internal/testsupport/integrationtest/harness_smoke_test.go:202`.
- Four unit sites on a duration from `Sub`, added to issue 5290: `internal/telnet/deadline_reader_test.go:61`, `internal/telnet/gateway_handler_test.go:2759`, `cmd/holomush/gateway_test.go:803` and `cmd/holomush/gateway_test.go:807`. The first two limit how far a deadline is in the future, and the last two limit a backoff gap. All four depend on the wall clock of the runner.

The p99 test of the alias cache is gone: pull request 5292 removed it for issue 5289.

So this part waits for issue 5290. Task 8.2 runs the analyzer over the tree first. A report at that point is a site that no issue lists: it goes to a new issue and is fixed before the group goes on.

Alternative: a text search in a shell task. It cannot follow a duration through a variable or a slice, which is the shape that failed in issue 5289.

Enforced by: `mise run test:gorules` for the analyzer, and `mise run lint` for the tree.

### D9: The order of the work and the first weeks

The work lands in two pull requests. The first holds D1 to D7 and the documents. The second holds D8, and it waits for issue 5290 to close.

All rows start `report-only` (D1). Unless a job breaks, the nightly workflow is green from its first run. A release needs one finished run: after the merge of the first pull request, the owner starts `slo-nightly.yml` by hand. After 7 nightly runs in a row in which a benchmark row passed, a pull request sets that row to `blocking` and links the runs. A waiver is the reverse pull request, with a tracking issue.

## Risks / Trade-offs

- [A blocking row goes red from runner load] → Rows start `report-only` and are promoted after 7 passing nights. The value is a median of 5 runs on a fixed runner size. A reviewed pull request sets a row back to `report-only`.
- [A release that is merged against a red check has no tag, and `main` holds an unpublished version] → The operator chose the stop at the tag. The plan run is red with the reason, and the first plan run after a green nightly makes the tag.
- [The nightly is green while the soak cannot drain] → The operator accepted this until issue 5056 closes. The job summary shows the three rows as `not-measured` with `#5056`.
- [The second lint run compiles the tree a second time and makes `mise run lint:go` slower] → It enables one analyzer only. If the time is a problem, the run moves to a task of its own in the same `lint` group.
- [`--enable-only` does not accept the name of a module plug-in in the pinned version] → Task 8.3 proves the second run on a planted site. The fallback is a second config file that enables only the analyzer and is passed with `--config`.
- [The clock skew measure is off by half a round trip] → The round trip is milliseconds and the limit is 5 s.
- [Pull request 5292 added four alias rows and the package `./internal/command/` to the old benchmark check, which this change deletes] → The four alias rows of D1 hold the same limit, 1000 ns/op, which is the 909 of the old file times its 110%. So the deletion loses no check.

## Requirement map

| Requirement | Decision |
|---|---|
| The registry is the only source of a limit | D1, D2 |
| A benchmark row is judged by the median of its runs | D2 |
| A metric row is judged from the measurements file | D2, D3, D5 |
| A row with no value counts as a miss | D2 |
| Only a blocking miss fails a job | D2, D6 |
| Each missed blocking target has one open issue | D4 |
| A job with no results reaches a person | D4, D6 |
| A failed report is not silent | D4 |
| A failed or stale nightly run stops the release tag | D7 |
| The release pull request shows the nightly result | D7 |
| A gating test sets no upper limit on elapsed wall-clock time | D8 |

## Reuse

- `docs/architecture/performance-targets.yaml` (new) follows the place and the one-row-per-entry shape of `docs/architecture/invariants.yaml`.
- `scripts/slo.py` (new) follows `scripts/release.py`: standard library only, YAML through `yq -o=json`, a `ValueError` for a refusal. It imports `REPO` and `run` from that module for its `gh` calls.
- `scripts/tests/test_slo.py` (new) follows `scripts/tests/test_release.py`: it imports the module and replaces its process calls with `monkeypatch`.
- The benchmark run reuses the task `test:bench` of `mise.toml`. `scripts/check-benchmark-regression.sh` (removed) gave the output parse that `bench_values` ports.
- `.benchmarks/baseline.txt` (removed) gave the seven policy limits.
- `.github/workflows/slo-nightly.yml` (new) follows the job steps of `.github/workflows/nightly-soak.yml`, the upload step of `.github/workflows/ci.yaml` and the download step of `.github/workflows/release.yaml`.
- `.github/workflows/benchmark-check.yml` (removed) is replaced by the job `bench`.
- The release rule extends `scripts/release.py` and `scripts/release-pr.sh`, and its tests extend `scripts/tests/support.py`, `scripts/tests/test_release.py` and `scripts/tests/test_release_pr.py`.
- `gorules/analyzers/wallclocklimit/plugin.go` (new) follows `gorules/analyzers/noremoteclockcompare/plugin.go`.
- `gorules/analyzers/wallclocklimit/wallclocklimit.go` (new) follows the layout of `gorules/analyzers/noremoteclockcompare/noremoteclockcompare.go` and resolves calls with `gorules/analyzers/internal/holomushlint/ast.go`.
- `gorules/analyzers/wallclocklimit/wallclocklimit_test.go` (new) follows `gorules/analyzers/noremoteclockcompare/noremoteclockcompare_test.go`.
- `site/src/content/docs/contributing/how-to/performance-targets.md` (new) follows `site/src/content/docs/contributing/how-to/quarantine.md`.

## Invariants

- I1: A limit of a performance target is written only in the registry. Enforced: `scripts/slo.py` (new). Test: none: a test of this property reads test files and workflow files for numbers, which is a test of text. Review holds it.
- I2: A row with no value never counts as a pass. Enforced: `scripts/slo.py` (new). Test: `test_a_row_with_no_value_is_not_measured` and `test_a_blocking_row_with_no_value_fails_the_job` in `scripts/tests/test_slo.py` (new).
- I3: If a blocking row is not `pass`, the job ends with a failure status, whatever the other rows hold. Enforced: `scripts/slo.py` (new). Test: `test_a_blocking_miss_fails_the_job` and `test_a_blocking_row_with_no_value_fails_the_job` in `scripts/tests/test_slo.py` (new).
- I4: The release plan writes no `tag` operation without a successful finished nightly run on `main` of at most 3 days. Enforced: `scripts/release-pr.sh`. Test: `test_no_tag_without_a_passing_nightly_run`, `test_a_green_run_of_another_branch_gives_no_tag` and `test_nightly_turns_at_exactly_three_days` in `scripts/tests/test_release_pr.py` and `scripts/tests/test_release.py`.
- I5: The report never closes the issue of a blocking row that has no result. Enforced: `scripts/slo.py` (new). Test: `test_a_job_with_no_results_file_counts_as_missed` and `test_a_blocking_row_that_was_not_measured_keeps_its_issue` in `scripts/tests/test_slo.py` (new).

## Not covered

- A benchmark name that ends in `-<digits>` by itself, such as a sub-benchmark `size-8`. On a machine with one processor Go prints no suffix, and the row can then match two printed names. The CI runners have more than one processor, and no row has such a name.
- Two runs that report at the same moment. The concurrency group of the workflow prevents it for this workflow, and nothing else calls the report.
- Two open issues with one title. The report comments on the lower number and leaves the other. A person closes the duplicate.
- An issue that lost the label `slo-miss`. The report does not find it and can open a second one.
- A nightly run that a person cancelled. Its conclusion is not `success`, so the release rule refuses until the next finished run.
- An elapsed time that reaches an assertion through a helper function, a struct field or a channel. The analysis stays inside one function declaration. The written rule and review cover these shapes.
- An upper limit on an elapsed time in a Playwright or vitest file. No such site exists, and no lint covers those files.
- The soak measurements while issue 5056 is open. The command fails before it measures, so the three rows have no value.
- A registry row whose `source` path does not exist. Nothing reads the path, and review checks it.
