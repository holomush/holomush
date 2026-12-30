# Spec Delta

## Purpose

Keeps one registry of performance targets, checks each target every night, tells a person about a miss, stops a release after a failed nightly run, and keeps wall-clock limits out of the test lanes that gate a merge.

## ADDED Requirements

### Requirement: The registry is the only source of a limit

The check SHALL take every limit from the registry of performance targets. It MUST refuse a registry in which a row lacks a field, two rows share an id, a limit is not a positive number, a state is neither `blocking` nor `report-only`, a report-only row names no tracking issue, or a row names both a benchmark and a metric or neither.

#### Scenario: Two rows share an id

- **WHEN** the check loads a registry with two rows of the id `policy.evaluate.single`
- **THEN** the check fails before it measures, and the message names `policy.evaluate.single`

#### Scenario: A report-only row has no tracking issue

- **WHEN** the check loads a registry with a `report-only` row that has no `tracking` value
- **THEN** the check fails before it measures, and the message names the id of the row

#### Scenario: A row names a benchmark and a metric

- **WHEN** the check loads a registry with a row that has both a `bench` entry and a `metric` entry
- **THEN** the check fails before it measures, and the message names the id of the row

### Requirement: A benchmark row is judged by the median of its runs

WHEN a job runs, the check SHALL take the median ns/op of the runs of each benchmark row and SHALL record `pass` when the median is at or under the limit of the row, and `miss` when it is above.

#### Scenario: One slow run does not fail a row

- **WHEN** a benchmark with the limit 1000 ns/op gives the runs 200, 210, 220, 230 and 5000 ns/op
- **THEN** the row has the value 220 ns/op and the result `pass`

#### Scenario: The median is above the limit

- **WHEN** a benchmark with the limit 1000 ns/op gives the runs 900, 1100, 1200, 1300 and 1400 ns/op
- **THEN** the row has the value 1200 ns/op and the result `miss`

#### Scenario: The output names a sub-benchmark with a processor suffix

- **WHEN** a row names `BenchmarkAliasCache_Resolve/system_alias` and the output line starts with `BenchmarkAliasCache_Resolve/system_alias-8`
- **THEN** the check takes the value of that line for the row

### Requirement: A metric row is judged from the measurements file

WHEN the command of a job has written the measurements file, the check SHALL compare the value of each metric row with the limit of the row. The file is a JSON object of metric names and numbers, and any tool can write it. This is the contract for the k6 load tests, and it changes INV-TELEMETRY-4 and INV-TELEMETRY-5 in `docs/architecture/invariants.yaml`.

#### Scenario: A value is above the limit

- **WHEN** a row reads the metric `audit_lag_p99_seconds` with the limit 5, and the file holds `{"audit_lag_p99_seconds": 7.5}`
- **THEN** the row has the result `miss`

#### Scenario: A value equals the limit

- **WHEN** a row reads the metric `goroutine_growth` with the limit 50, and the file holds `{"goroutine_growth": 50}`
- **THEN** the row has the result `pass`

#### Scenario: The file is empty

- **WHEN** the command of a job succeeds and leaves an empty measurements file, or a file that holds `null`
- **THEN** every metric row of the job has the result `not-measured`, and the check still prints its table

#### Scenario: The file holds a metric that no row reads

- **WHEN** the file holds `{"audit_lag_p99_seconds": 1.2, "extra": 9}` and no row reads `extra`
- **THEN** the check ignores `extra` and judges the row of `audit_lag_p99_seconds`

### Requirement: A row with no value counts as a miss

IF a row of the job gets no value, THEN the check SHALL record the result `not-measured` for it and SHALL treat the row as missed.

#### Scenario: The benchmark is gone

- **WHEN** a row names `BenchmarkRemoved` and the benchmark output of its package holds no line for it
- **THEN** the row has the result `not-measured`

#### Scenario: The command of the job fails

- **WHEN** the command of a job ends with a failure status after it wrote `{"heap_growth_bytes": 10}`
- **THEN** every metric row of the job has the result `not-measured`

#### Scenario: The file lacks a metric

- **WHEN** the command of a job succeeds and the file holds no `goroutine_growth`
- **THEN** the row that reads `goroutine_growth` has the result `not-measured`

### Requirement: Only a blocking miss fails a job

WHEN a blocking row of the job missed, the check SHALL end the job with a failure status. WHEN only report-only rows missed, the check SHALL end the job with a success status. It SHALL print one line per row with the limit, the value, the state and the result, and the tracking issue of a row that has one.

#### Scenario: A blocking row missed

- **WHEN** a job has one `blocking` row with the result `miss` and one with `pass`
- **THEN** the check ends with a failure status and writes both rows to the results file

#### Scenario: A blocking row was not measured

- **WHEN** a job has one `blocking` row with the result `not-measured`
- **THEN** the check ends with a failure status

#### Scenario: Only a report-only row missed

- **WHEN** the only missed row of a job is `report-only` with the tracking issue 5056
- **THEN** the check ends with a success status, and the line of the row shows `#5056`

#### Scenario: The job has no row

- **WHEN** the check runs for the job `load` and no row of the registry names that job
- **THEN** the check ends with a failure status and names `load`

### Requirement: Each missed blocking target has one open issue

WHEN the report runs, it SHALL keep exactly one open issue with the label `slo-miss` for each missed blocking target, found by the title `SLO missed: <id>`. On each later miss it SHALL add a comment to that issue. WHEN the target passes or is no longer a blocking row, the report SHALL close the issue with a comment.

#### Scenario: The first miss opens an issue

- **WHEN** the blocking target `policy.evaluate.single` missed and no open issue has the title `SLO missed: policy.evaluate.single`
- **THEN** the report creates that issue with the labels `bug`, `priority::high` and `slo-miss`, the assignee that the workflow gave, and a body with the limit, the value, the source and the link of the run

#### Scenario: A later miss adds a comment

- **WHEN** the target missed again and its issue is open
- **THEN** the report adds one comment with the new value and the link of the run, and creates no issue

#### Scenario: A row that was not measured keeps its issue

- **WHEN** the results file of a job holds a blocking target with the result `not-measured`, and the issue of that target is open
- **THEN** the report adds a comment and does not close the issue

#### Scenario: A pass closes the issue

- **WHEN** the target has the result `pass` and its issue is open
- **THEN** the report adds a comment with the link of the run and closes the issue

#### Scenario: A waived target closes its issue

- **WHEN** an open issue has the title `SLO missed: soak.heap-growth` and the row of that id is now `report-only`
- **THEN** the report closes the issue with a comment

### Requirement: A job with no results reaches a person

IF a job of the registry gave no results file, THEN the report SHALL treat each blocking row of that job as missed, and SHALL keep one open issue with the title `SLO run failed: <job>` until the job gives results again.

#### Scenario: The benchmark job ended before the check

- **WHEN** the report gets a results file for the job `soak` and none for the job `bench`
- **THEN** the report creates the issue `SLO run failed: bench`, and creates or updates the issue of each blocking row of `bench`

#### Scenario: The job gives results again

- **WHEN** the issue `SLO run failed: bench` is open and the report gets a results file for `bench`
- **THEN** the report closes that issue with a comment

### Requirement: A failed report is not silent

IF GitHub refuses a call of the report, THEN the report SHALL end with a failure status.

#### Scenario: The issue cannot be created

- **WHEN** a blocking target missed and the call that creates its issue fails
- **THEN** the report ends with a failure status

### Requirement: A failed or stale nightly run stops the release tag

WHILE the latest finished run of the nightly workflow on `main` did not succeed, or finished more than 3 days ago, the release plan SHALL ask for no tag and SHALL end with a failure status that names the run. A run that a person started counts in the same way as a scheduled run.

#### Scenario: The latest run failed

- **WHEN** a reviewed release merge has no tag and the latest finished nightly run has the conclusion `failure`
- **THEN** the plan gives no `tag` operation, ends with a failure status, and prints the link of the run

#### Scenario: The latest run is old

- **WHEN** the latest finished nightly run succeeded 4 days ago
- **THEN** the plan gives no `tag` operation and ends with a failure status

#### Scenario: The run is exactly at the limit

- **WHEN** the latest finished nightly run succeeded exactly 3 days ago
- **THEN** the plan gives the `tag` operation, and one second later it gives none

#### Scenario: Only another branch is green

- **WHEN** the latest finished nightly run on `main` failed, and a newer run of the same workflow on another branch succeeded
- **THEN** the plan gives no `tag` operation

#### Scenario: A newer run is still in progress

- **WHEN** the latest finished nightly run on `main` succeeded 1 day ago, and a newer run on `main` is in progress
- **THEN** the plan gives the `tag` operation

#### Scenario: No run exists

- **WHEN** the nightly workflow has no finished run on `main`
- **THEN** the plan gives no `tag` operation and ends with a failure status

#### Scenario: A manual run after a fix passes

- **WHEN** the latest finished nightly run is a manual run that succeeded 1 hour ago, and the scheduled run before it failed
- **THEN** the plan gives the `tag` operation for the reviewed release merge

### Requirement: The release pull request shows the nightly result

WHEN the check of the release pull request runs, it SHALL fail under the same condition that stops the release tag.

#### Scenario: The latest run failed

- **WHEN** the release pull request is otherwise eligible and the latest finished nightly run has the conclusion `failure`
- **THEN** the eligibility check fails with a message that names the run

### Requirement: A gating test sets no upper limit on elapsed wall-clock time

The lint SHALL report an assertion or a failing branch that puts an upper limit on a wall-clock duration that `time.Since` or the `Sub` method of `time.Time` gave, in a Go test file of the unit or integration lane. It MUST NOT report a lower limit, a duration inside a `testing/synctest` test, or a file that is not a test file.

#### Scenario: A testify assertion limits an elapsed time

- **WHEN** a test holds `elapsed := time.Since(start)` and `assert.Less(t, elapsed, 50*time.Millisecond)`
- **THEN** the lint reports the assertion

#### Scenario: A gomega matcher limits an elapsed time

- **WHEN** a test holds `Expect(time.Since(start)).To(BeNumerically("<", time.Second))`
- **THEN** the lint reports the matcher

#### Scenario: A percentile of stored durations fails a test

- **WHEN** a test appends `time.Since(start).Nanoseconds()` to a slice, sorts it, reads `p99` from it, and holds `if p99 > limit { t.Errorf(...) }`
- **THEN** the lint reports the comparison

#### Scenario: A limit is one side of a compound condition

- **WHEN** a test holds `gap := b.Sub(a)` and `assert.True(t, gap >= 50*time.Millisecond && gap <= 200*time.Millisecond)`
- **THEN** the lint reports the assertion

#### Scenario: A lower limit is allowed

- **WHEN** a test holds `assert.GreaterOrEqual(t, time.Since(start), 10*time.Millisecond)`
- **THEN** the lint reports nothing

#### Scenario: A test on a fake clock is allowed

- **WHEN** the comparison is inside the function that a `synctest.Test` call runs
- **THEN** the lint reports nothing

#### Scenario: Production code is not checked

- **WHEN** a file that is not a `_test.go` file holds `if time.Since(start) > limit { return err }`
- **THEN** the lint reports nothing
