---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-26T20:47:28+00:00
head: f9e8fe33c878eedf75995f047d8932f297ce1edb
round: 1
next_id: 16
lenses:
  spec-lint: not-applicable
  plan-approach: not-applicable
  plan-fit: not-applicable
  plan-edges: not-applicable
  verify: ok
  second-opinion: not-applicable
---

# Review

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|
| R-1 | verify | blocker | in-change | lint:docs-paths-sync passes when the issue gate or the local pr-prep lane uses its own path list without openspec/**/*.yaml. Only the route action and the CI step get an OpenSpec YAML path. | specs/ci-docs-only-routing/spec.md > Scenario: Drift fails the sync lint — "**WHEN** a consumer uses an independent path list that omits `openspec/**/*.yaml`" | Add an openspec/changes/x/.openspec.yaml path to the exempt case at pr-gate-paths.bats:32. Add a test_gate.py case that runs `gate.py fast` with only that file changed against origin/main and asserts lane=docs in the result file. |  | severity? should-fix 0.70 | unmet-requirement |
| R-2 | verify | blocker | in-change | ver-1.2: test_interruption_releases_lock waits for the child to print ready, but it needs the signal handlers of gate.py, which gate.py installs only after it starts the child. Order: child prints ready, the test sends SIGTERM, gate.py has no handler yet and dies with -15 instead of 143.; ver-2.2: `test_interruption_releases_lock` waits for `ready` from the `mise` stub, but it needs the SIGTERM handler of `gate.py`, which `gate.py` installs only after it starts that stub. Failing order: the stub starts and prints `ready`, the test sends SIGTERM, and `gate.py` has not yet reached `signal.signal`. The gate then dies with -15, and the test expects 143.; ver-3.1: test_interruption_releases_lock sends SIGTERM after the child prints ready, but the state it needs is the signal handler of gate.py, which gate.py installs only after it has started that child. | scripts/tests/test_gate.py:97 — "assert proc.stdout.readline().strip() == b"ready"" | ver-1.2: Block or handle SIGINT and SIGTERM in gate.py before Popen, and forward them once the child exists. Then the ready line proves the handlers. This also closes the window in which a signal orphans the child and writes no result.; ver-2.2: In `prep`, block SIGINT and SIGTERM before `Popen` and unblock them after the handlers are installed (restore the mask in the child), or install handlers before `Popen` that keep an early signal and forward it once the child exists. Then `ready` proves that the handler is active.; ver-3.1: Install the handlers in gate.py before Popen, and forward a signal that arrives before the child exists as soon as it does. Then ready proves the state. The failing order now: gate.py starts the child, the child prints ready, the test sends SIGTERM, and gate.py dies of the default action before line 105, so the exit is -15 and not 143 and the report has no status. |  |  | false-test |
| R-3 | verify | blocker | in-change | The full gate builds the host binary of each plugin two times from the same sources. `check` runs `plugin:build-all`, which includes the host platform, and `test:int` then runs `plugin:build:host`. This breaks 'Shared prerequisites MUST run once per gate for equivalent inputs.' | mise-tasks/test/int/_default:5 — "#MISE depends = ["plugin:build:host"]" | Split the platforms: let `check` and `test:int` depend on `plugin:build:host`, and give `docker:build` a task that builds the Linux targets only. Then each platform is built once in a full run. |  | severity? should-fix 0.71 | unmet-requirement |
| R-10 | verify | blocker | in-change | a verification run failed and matches no matrix row: exit 1 | review > unmatched-failure — "mise run pr-prep:full" | map the run to a scenario or fix it |  |  | unmet-requirement |
| R-11 | verify | blocker | in-change | the requirement 'OpenSpec artifacts are docs-only' is PARTIAL: The code holds, the tests do not prove it. Scenario 'Non-docs file under openspec runs full CI' has no test: add (["openspec/x_test.go"], "full") to test_route. In the scenarios 'OpenSpec-only change skips full CI' and 'Mixed change runs full CI' the tests assert the lane only. The jobs that run or skip for a lane rest on recorded GitHub runs, so a removed `if` on Build, Test, Vuln, Integration Test or E2E Test fails no test. A case that evaluates each job condition for docs, full and an empty lane closes that. | review > requirement — "OpenSpec artifacts are docs-only" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-12 | verify | blocker | in-change | the requirement 'Every copy of the docs-only path set is identical' is PARTIAL: Local validation, CI and the issue gate read scripts/paths through gate.py, and an absent or empty docs list fails the lint. But the sentence '`mise run lint:docs-paths-sync` MUST fail on an absent, empty or inconsistent machine-readable policy' does not hold for one input: an issue gate, or a pr-prep lane choice, with its own list that omits openspec/**/*.yaml. The lint passes, because neither consumer gets an OpenSpec YAML path in the cases it runs. See ver-1. | review > requirement — "Every copy of the docs-only path set is identical" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-13 | verify | blocker | in-change | the requirement 'One task runner' is PARTIAL: The code holds. The scenario 'A worktree already exists' also states that each run 'preserves the existing branch', and no test fails when the second run resets that branch (ver-4). | review > requirement — "One task runner" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-14 | verify | blocker | in-change | the requirement 'Each gate runs its work once' is PARTIAL: 'Shared prerequisites MUST run once per gate for equivalent inputs.' is false for `mise run pr-prep:full` on any change: it builds the host plugins two times (ver-1). 'Generated output drifts' has no test for a changed or untracked stub: `proto:check` and `web:generate:check` can lose their failure and every test passes. 'Full validation is forced' has no assertion that `check:full` runs (ver-3). | review > requirement — "Each gate runs its work once" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-15 | verify | blocker | in-change | the requirement 'The guard runs on docs-only changes' is PARTIAL: The code holds, but no test fails without it. If test:registry leaves the depends list of check:docs, or its -run pattern stops matching (go test then passes with no tests to run), or the orphan step is removed, every test still passes, because the repository holds no orphan. test_gate_result replaces mise with a stub and does not check which command the docs lane runs. A test can prove this before the merge, and tasks.md has no proof task for it. Fix: add a case that copies the repository to a temporary directory, adds an unregistered id of a migrated scope to a Markdown file under openspec/changes/, runs the docs lane command of ci.yaml there, and asserts a nonzero exit and the id in the output. | review > requirement — "The guard runs on docs-only changes" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-4 | verify | should-fix | in-change | site.yml also publishes to Cloudflare Pages after a manual dispatch on main and after a completed release run. design.md permits pushes only and records no deviation. | design.md > Decisions — "Permit Pages publication only on main pushes." | Record in design.md that a manual dispatch and a completed release also publish, or exclude workflow_dispatch from the condition at site.yml:39. |  |  | drift |
| R-5 | verify | should-fix | in-change | ver-1.4: The inner commands check:docs and check:full, which gate.py runs under its lock and report, are not hidden. No task in mise.toml sets hide, so `mise tasks` lists both, and check:full runs without the lock.; ver-2.7: The inner full command is not hidden. `check:full` has no `hide` key, so `mise tasks` lists it, and a contributor who runs it gets a full run with no lock and no result file. | design.md > Decisions — "Hide the two inner run commands." | ver-1.4: Set `hide = true` on check:full and check:docs, or record in design.md why they stay listed.; ver-2.7: Set `hide = true` on `check:full`, or record the deviation in design.md. |  |  | drift |
| R-6 | verify | should-fix | in-change | The forced-full case never checks that full validation runs. Its `mise` stub ignores its arguments, so the case passes if `gate.py` starts `check:docs` and writes `lane=full` in the result. | scripts/tests/test_gate.py:55 — "tool.write_text(f"#!/bin/sh\\nexit {exit_code}\\n")" | Let the stub record its arguments, and assert that the only call names `check:full` when forced and `check:docs` when not. |  |  | false-test |
| R-7 | verify | should-fix | in-change | The reopen case does not check that the second run preserves the branch. It asserts the status, the path and the number of worktrees, so it passes if the second run resets the branch to `origin/main` and drops its commits. | scripts/tests/local-commands.bats:90 — "[ "$(git worktree list \| wc -l)" -eq 2 ]" | Commit in the worktree between the two runs, and assert after the second run that the worktree is on `feature-one` at that commit. |  |  | false-test |
| R-8 | verify | should-fix | in-change | The gate does not order the generators before the tasks that compile their output. `check` lists `generated:check`, `lint`, `test`, `build` and `plugin:build-all` as parallel dependencies, and no Go task waits for `proto` or `generate:luabridge`. With two jobs, a compile can read `bindings_gen.go` while the generator rewrites it. | design.md > Decisions — "Order writes explicitly because" | Add `wait_for = ["generated:check"]` to the Go tasks that compile generated code, or run `generated:check` as a first step of `check` before the other tasks. |  |  | drift |
| R-9 | verify | should-fix | in-change | The fast gate builds the plugins for linux/amd64 and linux/arm64, although no task of the fast gate uses a Linux plugin binary. | design.md > Decisions — "Build host plugins for integration and Linux targets only for consumers that need them." | Use `plugin:build:host` in `check`, or record in design.md why the fast gate cross-compiles the plugins. |  |  | drift |

## Repeats

None.

## Accepted

| id | severity | disposition | reason | ticket |
|---|---|---|---|---|
| R-4 | should-fix | deferred | Decide logs these rows: none of them changes the behaviour or meets a requirement of the change | https://github.com/holomush/holomush/issues/5228 |
| R-5 | should-fix | deferred | Decide logs these rows: none of them changes the behaviour or meets a requirement of the change | https://github.com/holomush/holomush/issues/5228 |
| R-8 | should-fix | deferred | Decide logs these rows: none of them changes the behaviour or meets a requirement of the change | https://github.com/holomush/holomush/issues/5228 |
| R-9 | should-fix | deferred | Decide logs these rows: none of them changes the behaviour or meets a requirement of the change | https://github.com/holomush/holomush/issues/5228 |
| R-10 | blocker | accepted | Three local runs of mise run pr-prep:full at f9e8fe33 each failed on a different timing test outside this change (issues 4882 and 5226, and one net::ERR_NETWORK_CHANGED in a browser test). Each test passes alone. Hosted CI run 51993121383 passed all seven jobs at the same commit, and the operator accepted that run as the acceptance evidence. |  |

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | implementation | pass | f9e8fe33c878eedf75995f047d8932f297ce1edb | 9b1213c7f057f1b3481e9d9e7afad94631a16fe52e7202ab1cf8db7affbc6082 | 8b6bea3e4c53 | changes-requested | 15 | 0 | 0 | 0 |  |

## Judge

judge: 18 questions, 0.001 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| OpenSpec artifacts are docs-only | PARTIAL | scripts/paths/DOCS_ONLY_PATHS:6 — "openspec/**/*.yaml"; scripts/gate.py:71 — "return "docs" if paths and not outside(paths, ["DOCS"]) else "full""; .github/workflows/ci.yaml:41 — "lane=$(python3 -I "$gate" route "$BASE" "$HEAD_SHA")"; .github/workflows/ci.yaml:199 — "if: needs.route.outputs.lane == 'full'"; scripts/tests/test_gate.py:20 — "(["openspec/changes/example/.openspec.yaml"], "docs"),"; scripts/tests/test_gate.py:198 — "assert run_ci_route(repo, base=base) == "lane=full"" | The code holds, the tests do not prove it. Scenario 'Non-docs file under openspec runs full CI' has no test: add (["openspec/x_test.go"], "full") to test_route. In the scenarios 'OpenSpec-only change skips full CI' and 'Mixed change runs full CI' the tests assert the lane only. The jobs that run or skip for a lane rest on recorded GitHub runs, so a removed `if` on Build, Test, Vuln, Integration Test or E2E Test fails no test. A case that evaluates each job condition for docs, full and an empty lane closes that. | 1 |
| Every copy of the docs-only path set is identical | PARTIAL | scripts/gate.py:21 — "lines = (root / (group + "_ONLY_PATHS")).read_text().splitlines()"; scripts/gate.py:124 — "offenders = outside(names, ["DOCS", "DEPENDENCY", "REPO_CONFIG"])"; .github/workflows/issue-gate.yaml:168 — "scripts/pr-gate-paths.sh < "$LIST" > "$verdict" 2>&1 \|\| rc=$?"; CONTRIBUTING.md:159 — "The [path lists](scripts/paths/) define documentation, dependency and repository exemptions."; scripts/tests/test_gate.py:39 — "assert run_ci_route(tmp_path) == f"lane={expected}""; scripts/tests/pr-gate-paths.bats:117 — "@test "missing policy fails closed" {" | Local validation, CI and the issue gate read scripts/paths through gate.py, and an absent or empty docs list fails the lint. But the sentence '`mise run lint:docs-paths-sync` MUST fail on an absent, empty or inconsistent machine-readable policy' does not hold for one input: an issue gate, or a pr-prep lane choice, with its own list that omits openspec/**/*.yaml. The lint passes, because neither consumer gets an OpenSpec YAML path in the cases it runs. See ver-1. | 1 |
| One task runner | PARTIAL | mise-tasks/test/_default:7 — "gotestsum --format pkgname -- -race -count=1 "${@:-./...}""; scripts/tests/local-commands.bats:41 — "diff "$TMP/want" "$TMP/args""; scripts/tests/local-commands.bats:55 — "[ "$status" -eq 3 ]"; mise-tasks/workspace/new:30 — "echo "$TARGET""; scripts/tests/local-commands.bats:89 — "[ "$output" = "$TMP/.worktrees/feature-one" ]"; docs/reviews/tooling-migration.md:9 — "\| Old entry \| Decision \|" | The code holds. The scenario 'A worktree already exists' also states that each run 'preserves the existing branch', and no test fails when the second run resets that branch (ver-4). | 1 |
| Each gate runs its work once | PARTIAL | scripts/gate.py:75 — "if os.getenv("HOLOMUSH_PR_PREP_FORCE_FULL") == "1":"; scripts/e2e.sh:18 — "trap cleanup EXIT"; scripts/tests/e2e-script.bats:76 — "[ "$status" -eq 7 ]"; scripts/tests/test_gate.py:67 — "assert values["status"] == ("fail" if exit_code else "pass")"; mise.toml:201 — "DRIFT=$(git status --porcelain -- 'pkg/proto/*.pb.go' 'pkg/proto/*.connect.go'"; scripts/tests/generate-ebnf-check.bats:35 — "[ "$status" -ne 0 ]" | 'Shared prerequisites MUST run once per gate for equivalent inputs.' is false for `mise run pr-prep:full` on any change: it builds the host plugins two times (ver-1). 'Generated output drifts' has no test for a changed or untracked stub: `proto:check` and `web:generate:check` can lose their failure and every test passes. 'Full validation is forced' has no assertion that `check:full` runs (ver-3). | 1 |
| The guard runs on docs-only changes | PARTIAL | .github/workflows/ci.yaml:64 — "run: mise run check:docs"; scripts/gate.py:94 — "command = {"fast": "check", "full": "check:full", "docs": "check:docs"}[lane]"; mise.toml:558 — ""test:registry","; mise.toml:585 — "run = "go test ./test/meta/ -run 'TestEveryRegistryInvariantHasBinding\|TestProvenanceGuard\|TestOwnedPathsPartition'""; test/meta/invariant_registry_test.go:344 — "t.Errorf("orphan invariant %s referenced %d time(s) in spec trees but not in invariants.yaml", id, n)"; scripts/tests/test_gate.py:20 — "(["openspec/changes/example/.openspec.yaml"], "docs")," | The code holds, but no test fails without it. If test:registry leaves the depends list of check:docs, or its -run pattern stops matching (go test then passes with no tests to run), or the orphan step is removed, every test still passes, because the repository holds no orphan. test_gate_result replaces mise with a stub and does not check which command the docs lane runs. A test can prove this before the merge, and tasks.md has no proof task for it. Fix: add a case that copies the repository to a temporary directory, adds an unregistered id of a migrated scope to a Markdown file under openspec/changes/, runs the docs lane command of ci.yaml there, and asserts a nonzero exit and the id in the output. | 1 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| OpenSpec-only change skips full CI | scripts/tests/test_gate.py: test_route[openspec/changes/example/.openspec.yaml] | partial | pass | 1 |
| Non-docs file under openspec runs full CI |  | missing | not-run | 1 |
| Mixed change runs full CI | scripts/tests/test_gate.py: test_route[main.go, docs/how.md] | partial | pass | 1 |
| Comparison is incomplete | scripts/tests/test_gate.py: test_route_without_a_usable_base_is_full, test_lint_job_requires_a_routing_decision | covered | pass | 1 |
| Drift fails the sync lint | scripts/tests/test_gate.py: test_route[openspec/changes/example/.openspec.yaml] | partial | pass | 1 |
| A developer selects one package and test | scripts/tests/local-commands.bats: test passes scoped arguments to the test runner; test fails when the test runner fails | covered | pass | 1 |
| A worktree already exists | scripts/tests/local-commands.bats: workspace:new reopens an existing worktree | partial | pass | 1 |
| Full validation is forced | scripts/tests/test_gate.py: test_gate_result[1-23] | partial | pass | 1 |
| An end-to-end test fails | scripts/tests/e2e-script.bats: a failed browser test keeps its exit status after cleanup; scripts/tests/test_gate.py: test_gate_result[1-23] | covered | pass | 1 |
| Generated output drifts | scripts/tests/generate-ebnf-check.bats: generate:ebnf:check fails when the EBNF artifact has drifted | partial | pass | 1 |
| OpenSpec-only change with an orphan fails CI |  | missing | not-run | 1 |

### Not run

- Non-docs file under openspec runs full CI: No test routes a file under openspec/ that is neither Markdown nor YAML. With openspec/** in DOCS_ONLY_PATHS every test still passes and openspec/x_test.go takes the docs lane.
- OpenSpec-only change with an orphan fails CI: No committed test adds an orphan and checks that the docs lane fails and names the id. test_route proves only that an openspec YAML path selects the docs lane. TestEveryRegistryInvariantHasBinding runs the guard on a tree with no orphan. docs/reviews/tooling-migration.md records one manual run.

## Verification runs

- exit 0: `mise run check` (round 1)
- exit 1: `mise run pr-prep:full` (round 1)
- exit 0: `mise run test:scripts -- -q -k 'test_route_without_a_usable_base_is_full' # scripts/tests/test_gate.py::test_route_without_a_usable_base_is_full` (round 1)
- exit 0: `mise run test:scripts -- -q -k 'test_lint_job_requires_a_routing_decision' # scripts/tests/test_gate.py::test_lint_job_requires_a_routing_decision` (round 1)
- exit 0: `mise run test:scripts -- -q -k 'test_gate_result and 1-23' # scripts/tests/test_gate.py::test_gate_result[1-23]` (round 1)
- exit 0: `mise exec -- bats scripts/tests/local-commands.bats -f '^test passes scoped arguments to the test runner$'` (round 1)
- exit 0: `mise exec -- bats scripts/tests/local-commands.bats -f '^test fails when the test runner fails$'` (round 1)
- exit 0: `mise exec -- bats scripts/tests/local-commands.bats -f '^workspace:new reopens an existing worktree$'` (round 1)
- exit 0: `mise exec -- bats scripts/tests/e2e-script.bats -f '^a failed browser test keeps its exit status after cleanup$'` (round 1)
- exit 0: `mise exec -- bats scripts/tests/generate-ebnf-check.bats -f '^generate:ebnf:check fails when the EBNF artifact has drifted$'` (round 1)
- exit 0: `mise run test:scripts -- -q -k 'test_route and paths4-docs' # pytest id test_route[paths4-docs] is the case scripts/tests/test_gate.py: test_route[openspec/changes/example/.openspec.yaml]` (round 1)
- exit 0: `mise run test:scripts -- -q -k 'test_route and paths3-full' # pytest id test_route[paths3-full] is the case scripts/tests/test_gate.py: test_route[main.go, docs/how.md]` (round 1)

## Dropped

None.

## Lens notes

- verify: The run `mise run pr-prep:full` failed with exit 1. verification-runs.txt names no failing test and the handoff directory holds no log, so its cause is not known here. The tests cited for these two requirements run under `mise run check`, which passed.
- verify: The tasks list has no open task, and tasks.md has no `Verify by a read of` sentence.
- verify: CONTRIBUTING.md:214-215 still says that a stand-in job reports the required checks for documentation-only PRs. The stand-in workflow is gone: Lint runs the docs checks and the other jobs are skipped.
- verify: The pull request template reaches scripts/paths through the 'Exempt by file path' section of CONTRIBUTING.md, one link away. This was read as a reference to the canonical source.
- verify: When the route job fails, Lint fails and the other five CI jobs are skipped. The failed routing decision therefore shows on Lint alone.
- verify: The failed run `mise run pr-prep:full`: three logs of the full gate at the change's worktree each stop on a different test. They are TestProjectionCapturesPoisonToDLQAfterMaxDeliver (integration), admin-portal.spec.ts:172 with net::ERR_NETWORK_CHANGED (browser), and TestCoordinatorRequestInvalidationReturnsRateLimitedWhenProbeAndPillRefuses (unit). The change edits none of that behavior (one comment in the last file), and the gate reported each failure correctly, so no grade rests on them. No log shows a full pass at this head, and the acceptance command of proposal.md names this gate.
- verify: The browser-failure log shows the scenario 'An end-to-end test fails' on real containers: the run failed, the summary recorded the failure, and the containers, volumes and networks were removed.
- verify: `generate-ebnf-check.bats` runs `generate:ebnf:check` two more times inside `check`, after `generated:check` ran it. One of the two has the same input. It tests the check itself, so ver-1 does not count it.
- verify: No case passes a test filter that contains a space, so an unquoted `$@` in mise-tasks/test/_default would pass every case. The code quotes it. No scenario names a filter with a space.
- verify: `test/meta/codegen_stale_diff_gate_test.go` compares renovate.json, mise.toml, the buf templates and go.mod, and runs no project code. It belongs to no scenario of this batch and proves nothing about 'Generated output drifts'.
- verify: Batch 2 read the tests that touch its two requirements. It did not read the other changed tests of the diff.
- verify: The code of the requirement holds by a read: the Lint job of ci.yaml runs `mise run check:docs` in the docs lane, check:docs depends on test:registry, and test:registry runs the test that holds the orphan check. That test prints each unregistered id.
- verify: The requirement says that CI runs `mise run pr-prep:docs`. CI runs `mise run check:docs` directly, which is the task that pr-prep:docs runs through gate.py. The checks are the same, so this lowers no grade, but the archived spec text will name a command that ci.yaml does not call.
- verify: docs/reviews/tooling-migration.md:168 records a manual run in which an unregistered id in an OpenSpec design made `mise run test:registry` fail. It is a run of that task and not of the docs lane, and it does not repeat.
- verify: verification-runs.txt gives exit 1 for `mise run pr-prep:full` and names no test or log, so this batch could not tie the failure to a requirement. `mise run check` passed, and it includes test/meta and scripts/tests/test_gate.py.
- verify: This batch read the tests that touch its requirement (scripts/tests/test_gate.py, test/meta/invariant_registry_test.go, scripts/tests/test_ci_setup.py, scripts/tests/local-commands.bats). It did not read the release, deployment and browser tests of the diff, which belong to no scenario of this batch.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/ci-docs-only-routing/spec.md","Scenario: Drift fails the sync lint"],"**WHEN** a consumer uses an independent path list that omits `openspec/**/*.yaml`"] | fixed | 56a429af41ffde0bc05220328c28d1bf07613f58 | 1 |  | severity? should-fix 0.70 | lint:docs-paths-sync passes when the issue gate or the local pr-prep lane uses its own path list without openspec/**/*.yaml. Only the route action and the CI step get an OpenSpec YAML path. |
| R-2 | 1 | 1 | blocker | in-change | false-test | ["path","scripts/tests/test_gate.py",97] | fixed | 6d9467f76dfe2f3f1fc083771573c929cae7c4f5 | 1 |  |  | ver-1.2: test_interruption_releases_lock waits for the child to print ready, but it needs the signal handlers of gate.py, which gate.py installs only after it starts the child. Order: child prints ready, the test sends SIGTERM, gate.py has no handler yet and dies with -15 instead of 143.; ver-2.2: `test_interruption_releases_lock` waits for `ready` from the `mise` stub, but it needs the SIGTERM handler of `gate.py`, which `gate.py` installs only after it starts that stub. Failing order: the stub starts and prints `ready`, the test sends SIGTERM, and `gate.py` has not yet reached `signal.signal`. The gate then dies with -15, and the test expects 143.; ver-3.1: test_interruption_releases_lock sends SIGTERM after the child prints ready, but the state it needs is the signal handler of gate.py, which gate.py installs only after it has started that child. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["path","mise-tasks/test/int/_default",5] | fixed | 44bf43bbb9275411ec1858f33b48775b74805bba | 1 |  | severity? should-fix 0.71 | The full gate builds the host binary of each plugin two times from the same sources. `check` runs `plugin:build-all`, which includes the host platform, and `test:int` then runs `plugin:build:host`. This breaks 'Shared prerequisites MUST run once per gate for equivalent inputs.' |
| R-4 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","Decisions"],"Permit Pages publication only on main pushes."] | deferred | ticket: https://github.com/holomush/holomush/issues/5228; reason: Decide logs these rows: none of them changes the behaviour or meets a requirement of the change |  |  |  | site.yml also publishes to Cloudflare Pages after a manual dispatch on main and after a completed release run. design.md permits pushes only and records no deviation. |
| R-5 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","Decisions"],"Hide the two inner run commands."] | deferred | ticket: https://github.com/holomush/holomush/issues/5228; reason: Decide logs these rows: none of them changes the behaviour or meets a requirement of the change |  |  |  | ver-1.4: The inner commands check:docs and check:full, which gate.py runs under its lock and report, are not hidden. No task in mise.toml sets hide, so `mise tasks` lists both, and check:full runs without the lock.; ver-2.7: The inner full command is not hidden. `check:full` has no `hide` key, so `mise tasks` lists it, and a contributor who runs it gets a full run with no lock and no result file. |
| R-6 | 1 | 1 | should-fix | in-change | false-test | ["path","scripts/tests/test_gate.py",55] | fixed | 56a429af41ffde0bc05220328c28d1bf07613f58 | 1 |  |  | The forced-full case never checks that full validation runs. Its `mise` stub ignores its arguments, so the case passes if `gate.py` starts `check:docs` and writes `lane=full` in the result. |
| R-7 | 1 | 1 | should-fix | in-change | false-test | ["path","scripts/tests/local-commands.bats",90] | fixed | 56a429af41ffde0bc05220328c28d1bf07613f58 | 1 |  |  | The reopen case does not check that the second run preserves the branch. It asserts the status, the path and the number of worktrees, so it passes if the second run resets the branch to `origin/main` and drops its commits. |
| R-8 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","Decisions"],"Order writes explicitly because"] | deferred | ticket: https://github.com/holomush/holomush/issues/5228; reason: Decide logs these rows: none of them changes the behaviour or meets a requirement of the change |  |  |  | The gate does not order the generators before the tasks that compile their output. `check` lists `generated:check`, `lint`, `test`, `build` and `plugin:build-all` as parallel dependencies, and no Go task waits for `proto` or `generate:luabridge`. With two jobs, a compile can read `bindings_gen.go` while the generator rewrites it. |
| R-9 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","Decisions"],"Build host plugins for integration and Linux targets only for consumers that need them."] | deferred | ticket: https://github.com/holomush/holomush/issues/5228; reason: Decide logs these rows: none of them changes the behaviour or meets a requirement of the change |  |  |  | The fast gate builds the plugins for linux/amd64 and linux/arm64, although no task of the fast gate uses a Linux plugin binary. |
| R-10 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["review","unmatched-failure"],"mise run pr-prep:full"] | accepted | ticket: none; reason: Three local runs of mise run pr-prep:full at f9e8fe33 each failed on a different timing test outside this change (issues 4882 and 5226, and one net::ERR_NETWORK_CHANGED in a browser test). Each test passes alone. Hosted CI run 51993121383 passed all seven jobs at the same commit, and the operator accepted that run as the acceptance evidence. |  | operator override |  | a verification run failed and matches no matrix row: exit 1 |
| R-11 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"OpenSpec artifacts are docs-only"] | fixed | 56a429af41ffde0bc05220328c28d1bf07613f58 | 1 |  |  | the requirement 'OpenSpec artifacts are docs-only' is PARTIAL: The code holds, the tests do not prove it. Scenario 'Non-docs file under openspec runs full CI' has no test: add (["openspec/x_test.go"], "full") to test_route. In the scenarios 'OpenSpec-only change skips full CI' and 'Mixed change runs full CI' the tests assert the lane only. The jobs that run or skip for a lane rest on recorded GitHub runs, so a removed `if` on Build, Test, Vuln, Integration Test or E2E Test fails no test. A case that evaluates each job condition for docs, full and an empty lane closes that. |
| R-12 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Every copy of the docs-only path set is identical"] | fixed | 56a429af41ffde0bc05220328c28d1bf07613f58 | 1 |  |  | the requirement 'Every copy of the docs-only path set is identical' is PARTIAL: Local validation, CI and the issue gate read scripts/paths through gate.py, and an absent or empty docs list fails the lint. But the sentence '`mise run lint:docs-paths-sync` MUST fail on an absent, empty or inconsistent machine-readable policy' does not hold for one input: an issue gate, or a pr-prep lane choice, with its own list that omits openspec/**/*.yaml. The lint passes, because neither consumer gets an OpenSpec YAML path in the cases it runs. See ver-1. |
| R-13 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"One task runner"] | fixed | 56a429af41ffde0bc05220328c28d1bf07613f58 | 1 |  |  | the requirement 'One task runner' is PARTIAL: The code holds. The scenario 'A worktree already exists' also states that each run 'preserves the existing branch', and no test fails when the second run resets that branch (ver-4). |
| R-14 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Each gate runs its work once"] | fixed | 44bf43bbb9275411ec1858f33b48775b74805bba | 1 |  |  | the requirement 'Each gate runs its work once' is PARTIAL: 'Shared prerequisites MUST run once per gate for equivalent inputs.' is false for `mise run pr-prep:full` on any change: it builds the host plugins two times (ver-1). 'Generated output drifts' has no test for a changed or untracked stub: `proto:check` and `web:generate:check` can lose their failure and every test passes. 'Full validation is forced' has no assertion that `check:full` runs (ver-3). |
| R-15 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"The guard runs on docs-only changes"] | fixed | 56a429af41ffde0bc05220328c28d1bf07613f58 | 1 |  |  | the requirement 'The guard runs on docs-only changes' is PARTIAL: The code holds, but no test fails without it. If test:registry leaves the depends list of check:docs, or its -run pattern stops matching (go test then passes with no tests to run), or the orphan step is removed, every test still passes, because the repository holds no orphan. test_gate_result replaces mise with a stub and does not check which command the docs lane runs. A test can prove this before the merge, and tasks.md has no proof task for it. Fix: add a case that copies the repository to a temporary directory, adds an unregistered id of a migrated scope to a Markdown file under openspec/changes/, runs the docs lane command of ci.yaml there, and asserts a nonzero exit and the id in the output. |

## Reviewed files

| path | content | patch |
|---|---|---|
| .changes/header.tpl.md | 823004d92fa0e07c3d74d7b9726c3b4940a205c8 | sha256:374f8557b23eb98374da339b8b9f20dc95617cfa7afbf111b0f0b8356f41a8cf |
| .changes/unreleased/.gitkeep | e69de29bb2d1d6434b8b29ae775ad8c2e48c5391 | sha256:e8b623dc1ffdcfd9da879d2c5db96a41735a834917647bbd2eca6ef4d53324bd |
| .changes/unreleased/Fixes-20261221-212355.396631000.yaml | 7f5971baa22f40340e84d95d53a1430d3e2c0cfa | sha256:8dd6ce6c876c4d06bfd2d318dcc6e436fbe27feabf9582e57736b115c7a827ff |
| .changes/unreleased/Fixes-20261221-212355.436846000.yaml | 4b362bcbfeba2d7c6c69f6e3059c24fda0efbce8 | sha256:2825cacc14b3e4c3f5d824692103a8ec846e1522eda8d76821d5c73a4b4a2ca9 |
| .changes/unreleased/Security-20261221-221809.442270000.yaml | 40f8c31b53c915d5feca47e998b0b912aa826000 | sha256:aec996bdb882abfd92b3f488e1ee2f4d45042fa35e8cf0228b4169927eefcfb1 |
| .changes/v0.13.0.md | e55b1af91074496906ce2e725c5aab13a61a1556 | sha256:770578dca92918419da9f3115e7c1c34508cf00066c581f14be5365181ebcfe0 |
| .changie.yaml | 6afea0d95d854af865159da8eac897e432dd86de | sha256:09e027f2d0be6ce2ec7d04e0595bc34ac8f0329bd7bbde54f7bfa95f9e17f4a5 |
| .claude/.gitignore | 229a5451a19594401457edcaf4ee8a18fd26ceac | sha256:38d003d20d254de0b9018c37bf8c581416f43d2c65065fead4bd4335fbe8a0b4 |
| .claude/agent-memory/abac-reviewer/MEMORY.md | absent | sha256:5b8105c06731554c0651db6273a75c2342f671153b953e05a3624cfb56237543 |
| .claude/agent-memory/crypto-reviewer/MEMORY.md | absent | sha256:51feaf72f9bf7868d72b2e58ef899131647a09746a2b83b9f140eb0aebf4670c |
| .claude/agent-memory/crypto-reviewer/project_harness_crypto_readback.md | absent | sha256:0796e189b2e343e40afbab6e7b216f1571fabe05bf3a87b2755ec57e3b0cf2c9 |
| .claude/agent-memory/crypto-reviewer/project_readback_decrypt.md | absent | sha256:61bf42502ffb85334a8247a9ca02b33a50c006e80a0fce2d4934cf124ee3734f |
| .claude/agents/abac-reviewer.md | 8810381fd98835e77a387e1c2f4190a7c455d770 | sha256:e3ba700906fd5399ed4f33c8a8c0412543283cda46f95534196c96ce784930d6 |
| .claude/agents/adr-extractor.md | cd1b05da9b787c12a99d634ed7b729ca9d1de748 | sha256:c4a57f790f2f5a1c38d8b72602f19b52d2b96c2c33be96520e3a94bbbf390ff4 |
| .claude/agents/adr-extractor.testdata/README.md | d8499efb3a43c634e8f27c72e59c27bf4f67623a | sha256:e06435e885457d481341eb0d922bf1956c7fe1a943dff32e4ee6a47c62c851bd |
| .claude/agents/branch-readiness-check.md | 46ee442e91733c3df05f4e0890358b8c39efa381 | sha256:0af0d2418e4ad25f3abc8f9a4b656ffbc26d68a5e5486d7270cec65097db822f |
| .claude/agents/crypto-reviewer.md | 4990b539cd4ed77529bef5e50b3df14567fd6129 | sha256:698de2ac071604b9be4a78505ef4fc905ca7065a2088ed38f2434f27855547a1 |
| .claude/agents/local-check.md | 6651dec455a69b135de8e4c90a2515ccb99f3166 | sha256:b04531fcbdab27b72a9e9a7fe3c430cab7cc802a1afbcb75ec7ff1126814d3a1 |
| .claude/agents/local-pr-prep.md | 93c612fc41220eb0cf42343cac53e7e75715000e | sha256:35d93cc752b07fe6ee7de21594eeb281e3f842bd8bb655085830e3fe183762d1 |
| .claude/hooks/domain-review-gate.sh | 3081b6effcabc24bfa6aecc812d5d8e1e78b8682 | sha256:6522e0726dd3b2a8fafa6b5d2c0e3090e8788725594ebf960e333164f038cf54 |
| .claude/hooks/domain-review-gate.test.sh | 24b3081b6c1658ac62dcf2b1876f079e24e342e8 | sha256:00a32dd1ae8215726594c44589ebd490945c6be2ff5a334b0aef08a8fe9bb6c8 |
| .claude/hooks/enforce-task-runner.sh | b3d60fc786411287c7101a88bdc77d6cb496b057 | sha256:88bcfb04ca77622c2a6e09bb135d31d692891cdbe2b1d3fd4575a3cb356da5ac |
| .claude/hooks/enforce-task-runner.test.sh | 33e030adb3714242710e78702103b73451204289 | sha256:ed2eb38b5e61b6b6d1587bdc6c8505abf4a5dd42d2e212106e64d14d1951b5cf |
| .claude/hooks/nudge-probe-over-rg.sh | absent | sha256:c88132f44d5b8e89b7044506b3bf4d0c122c8e9c3693d69ff3d1ab0157dac524 |
| .claude/hooks/remind-pre-action-review.sh | absent | sha256:54e891c200ebbc1d656e7475ee77ba2b49ff68fbfdcb6b710edfe01867188b17 |
| .claude/hooks/require-grepping-skill.sh | absent | sha256:058d0a916353ad09a974c6910a05da6064a3cf4e78334dc80279b5d73ab76b19 |
| .claude/hooks/session-reminder.sh | absent | sha256:55531f0cb6dc54ad5fb6ad1499e003e2dff299bce447468df20aa08c36d8109c |
| .claude/hooks/warn-default-workspace.sh | aff6528f9b9ead5089ed65314449e6d74ce79557 | sha256:a41cd19bab174de85048222691abc0d4419434a6d39f352af8829098a079c226 |
| .claude/hooks/worktree-create.sh | 07c86e1fe1abacfa52d9e89976313e3e1c0c10cd | sha256:4e3016d7605b0d507d5bb6e728d59faaf01ff2df69154d49a8d1422b6ddf8bcd |
| .claude/hooks/worktree-remove.sh | 4174d44b4f755c69404f472f4b792ce1ea98f4b0 | sha256:7cdde05ad58df0fba6e665f74b60fdac08a7e07388a2367d4fa82b9078e5e3ed |
| .claude/references/invariants-detail.md | 863362fa446104d3706967d28f333cd7026ff82a | sha256:99ce26149198c674cc63d6dadaceb1a35f2add2e290827b74dbec41eb3e983c9 |
| .claude/references/testing-detail.md | e83f3681d3228bcaa52c9fcad9f8fd1dd93711d6 | sha256:be2a64b4e25b548f3fb4a4013eed42fb033c112ded0afd38a84afbb4b11d3550 |
| .claude/rules/abac-providers.md | efb3090a7bf661a13febae5f57a1ca5678a43b43 | sha256:f027c4ee97be04db3a700802b278f0b320fd65c1f6a4a9e4487f861b16388862 |
| .claude/rules/branding.md | afc09f0493a837a3d8ef7623a56af7701dd1a09c | sha256:3e5f3934c91556615896fc5b7f334bc3896c3086737e4ad9c37ac115bd89d5d8 |
| .claude/rules/database-migrations.md | fa67d949bfd69bf1765dee1bea8571ebb6de81e6 | sha256:61d70e1772fa1616380f8d3beae12578072615bdcb2fe37f70a588c799cc2885 |
| .claude/rules/event-conventions.md | 3814220b56909d31406e5bee1d0e0377e950af0d | sha256:cf79d065ee6b6aad4e3810defbef7c76571a3918f7359f57acc874eaffa98aa6 |
| .claude/rules/event-interfaces.md | 77f6ac4df285f6445a921be03c383355dc2894f4 | sha256:bafe4c0474c0786219501e4393e293fa6465721c333e1ec6f2abbcabe723c48a |
| .claude/rules/gateway-boundary.md | 05b1a24ca2309130b1797f26ca8eab0e69f2b8d1 | sha256:bafe4c0474c0786219501e4393e293fa6465721c333e1ec6f2abbcabe723c48a |
| .claude/rules/generated-code.md | 1faaab306c8eccbc5100ae1dbc148bf593ed849d | sha256:e898b70cb9e8c78c2c59bfc71d19df539295bd8c8f2c9d0b4c38e84d032848a0 |
| .claude/rules/go-conventions.md | 5bf77ba4852709a174353ffc9de920a7fe7f42c4 | sha256:222faf6e9509a01eee89b3394bed3c5a34e8e61c6d488e42fbb76417ed1d76b6 |
| .claude/rules/grpc-errors.md | 7cd2fa428dc5eddb2b3800892aadfcdbd022ae8d | sha256:f44f535a7cbad8487695e200fa467cbcf268da3a4c222b654eeb87afff2652c4 |
| .claude/rules/invariants.md | 9f056e03b9bd695b5e5745213ad1d5046f939d8a | sha256:b068b12072c9e95264f91eb33474117c190938dc3ff40070069eeb351efc4b67 |
| .claude/rules/landing-the-plane.md | fef92129b4f1159673a41b4d9cfcea96a394e6d7 | sha256:0ae769448160f8d384eadfeed08a94b8237106aec3e436dcf04f17ea8a86fc19 |
| .claude/rules/license-headers.md | 960f08745c18f9e80a058218030d67dad3ab72f7 | sha256:d0df861d48c13263b77638d16a964980d9ba437c07681635190c69471674e7e3 |
| .claude/rules/logging.md | 0c84ee631eeb16193f70317a1059fddc10764988 | sha256:8fc3aa04434747495748b7511739c957e1b01d5bc9c74e4add1dae944cf67fab |
| .claude/rules/plugin-manifest.md | 0a059ded65cc3ade0b233b33a20334aef78b9ff2 | sha256:9a15a4f98efa0df8dd46d2aa5d7489c679e36977390fe1f7875d55fb3f278669 |
| .claude/rules/plugin-runtime-symmetry.md | 7b5ca46e1a42e0ef9a7580f70d5d91db422482ed | sha256:bafe4c0474c0786219501e4393e293fa6465721c333e1ec6f2abbcabe723c48a |
| .claude/rules/proto-doc-comments.md | 1173c59443cf49811e9976b0a8c90dc434cfb02b | sha256:2f2cd9a32fd2d29a16017a095b807488631b7ddff60dfc62a990e45c46b57a1f |
| .claude/rules/references/design-review-learnings.md | absent | sha256:4aa806bd6d87f1d1ef9cbc6382f839e57708d8579d0b968f2629ab8e5ce90a69 |
| .claude/rules/references/invariants-detail.md | absent | sha256:d312145779a63baeb938a955dea0590f51631764ffb9f8d37b8fb45e665c0c4c |
| .claude/rules/references/plan-review-learnings.md | absent | sha256:57a1e35d71ab564043ab0c42e950708d36cf66545744fa0913aa3da7ab0d3e27 |
| .claude/rules/references/testing-detail.md | absent | sha256:e32de1c43386eff11695a48fd80f5f615bbcb66160c5d9d6786d164dfd9baef2 |
| .claude/rules/search-tools.md | c523dbf205291b3a24d1ce59c9541361f572acf3 | sha256:a361d92df7379ca243dd119869f9843a78991ce0b74f239c709d8f13d184a25e |
| .claude/rules/subagent-briefing.md | 570e0b46bed22c70c44ea867edd171e52cd04649 | sha256:1ff008980e711e9fd82b161c8677dd498bceceafda253adb14214178b725d5be |
| .claude/rules/terminology.md | f832abfdf087a45a690e6c6fd00c499a181fb3f1 | sha256:bafe4c0474c0786219501e4393e293fa6465721c333e1ec6f2abbcabe723c48a |
| .claude/rules/testing.md | 4c523161f41b291e5f5d7abcf3a32a0d0c2c5d6a | sha256:7ef260dea52ceac93eb96e1f15699f6ff609782f245baf62780ab73c0ce592e6 |
| .claude/settings.json | 43ba3a869a4ae31fbff2b333210ef16dadb37e80 | sha256:abdbca01c562c3991cbe328c5123f8a3a7c91260dd712ffe7eb41a3b9d4d5919 |
| .claude/skills/bug-triage/SKILL.md | d8af72f166431ff32089347b246962b42a43360c | sha256:907b69f8eaa3d846030d33517e063be20f91068dddec0f67de219243a739f0ff |
| .claude/skills/capture-adrs/SKILL.md | 5fd3db2c2792ef54cca50cfa22aae5d74699b578 | sha256:c0db57fce7eaf35c29b0e92e0c58267f7474391c9899ca0d51d069fcdc346a4f |
| .claude/skills/holomush-dev/.claude-plugin/plugin.json | 978d436907cf364c305a4aed75fceafa10726cdb | sha256:51aec48d464d8fce4ee050b9d7ebd66d760b41c33694ea78fb7ae80f59aaa274 |
| .claude/skills/holomush-dev/scripts/pyproject.toml | absent | sha256:a74b57050bfb4204a72837bcaff3b75f071d1c3e3d4203b1d42872b64eeac230 |
| .claude/skills/holomush-dev/scripts/release_notes_collect.py | absent | sha256:b23df81794121330a21894dbaf756fb406635fbef2c7b30db8da67a76ccf1495 |
| .claude/skills/holomush-dev/scripts/release_notes_publish.py | absent | sha256:5d16a751115ea3dce574722a48b9a93637344b3de668759c5d2a4bf180b514a4 |
| .claude/skills/holomush-dev/scripts/tests/test_release_notes.py | absent | sha256:724631229c9df3935665d98dbb3beba2186d08e1a170484e72cd5e26b9218b93 |
| .claude/skills/holomush-dev/scripts/uv.lock | absent | sha256:8020d7ff919698e23a2a857fc36d8f53c5451a4d0dc0c69d2d5bf843ba788c5b |
| .claude/skills/holomush-dev/skills/landing-sequence/SKILL.md | absent | sha256:f158eb2dbd6eafb6c1334a3f408d9820eb08933ce226cbfb932044bafe254fa4 |
| .claude/skills/holomush-dev/skills/pr-prep/SKILL.md | absent | sha256:7e8395c9894a59d4ababe6279c8cbbc1fbe090041833235acb9018252a8ac993 |
| .claude/skills/holomush-dev/skills/release-notes/SKILL.md | absent | sha256:9a9e0099e30a5cb5a72541fe8c11962c9b48d7297c0323f8c4382585f41e9eb9 |
| .claude/skills/holomush-dev/skills/review-abac/SKILL.md | dd4e7d41d66ce692e01eb10ea99cb119ebe5b258 | sha256:07987460936de1fd667f70a5dbe912f4fd395a46704a230da5244eddc4b595c3 |
| .claude/skills/holomush-dev/skills/review-crypto/SKILL.md | ab3ff748b6496d8f252c1e5b97eb4d2868550b7b | sha256:b7269bb14e7818a302e86cf3d25eeda97dc7156acf300e941479f3ec57a296b7 |
| .claude/skills/holomush-dev/skills/spawn-workspace/SKILL.md | absent | sha256:7849af2d8c83a7e37244fc6db20bc9cd7f7c236c10056cd9fc4ac473c109ba4a |
| .claude/skills/new-integration-test/SKILL.md | 9e26e4eac73ee0dddda81f85d1bfc0f84df46436 | sha256:62bf3ee49c1a4c3526a1a1aff6a4a136a144ce90c16de68643a2a713998fc94c |
| .claude/skills/new-migration/SKILL.md | e5dceb132d92c34c18374a85ca47d2d50ed64bd0 | sha256:a6028dcae206b48824cb25353b0f1e1041537efc7f1e98fa006270945b355d31 |
| .claude/skills/tracking-audit/SKILL.md | ec645301814929bc11494d82103db0f7f25ef21b | sha256:9e6b47388f1a60845fa03f86ac0b936c2e70d66425a02340290d60872c8d5b39 |
| .claude/skills/tracking-audit/audit.py | 65b8312fc3dc53d57de61066b09794c03099163d | sha256:e548b9dffc3bd8b34c1338f6f25911170c43a5333becadda2d2811fcfa2b07bb |
| .codecov.yml | 2cc24cc31b7da547a98e5d13bb0a541cf421ca3e | sha256:3038e324f21fa78de59ad269f04829d68328e317027a4f8b076eb1084405163c |
| .github/ISSUE_TEMPLATE/bug_report.yml | 6a2e520341dbe9e2d52f9ef34314c0cd1d5f9803 | sha256:e157be32e3cca16351205442986d28e89078b393180b845c29542e903d511b2f |
| .github/ISSUE_TEMPLATE/chore.yml | a81787655c3136597c1232862b62c3ed7fca8b32 | sha256:9e64b8a413af294317bcafb5fccf1828f622046a3f11425e20defcab83fde9f1 |
| .github/PULL_REQUEST_TEMPLATE.md | ebf3d171788118c71c50e0a15601db70c0698df0 | sha256:1b1559ace97c6c908262d6cadf57b74d6b6ff7fd30251924158780055965b683 |
| .github/PULL_REQUEST_TEMPLATE/chore.md | f614d439e224e4c0e4829adef04ec83c4c18385b | sha256:7db9006f624bc0bb7446082bc26811fb20b3e931ed315471dbae4473b7e6f4e8 |
| .github/PULL_REQUEST_TEMPLATE/enhancement.md | ec8a0108f8a7f5b8cbf84c2830849b3fe4d8f2fd | sha256:d35bbf3eec2629f25b5232d77bcedd28a8901c723c55c95facc9ff6785fd1b84 |
| .github/PULL_REQUEST_TEMPLATE/feature.md | b73d7ed8feed93bcfb03c091475966e811ca4c6f | sha256:d35bbf3eec2629f25b5232d77bcedd28a8901c723c55c95facc9ff6785fd1b84 |
| .github/PULL_REQUEST_TEMPLATE/fix.md | 978037c8ab635a48e6552f96d1605b0013e27db8 | sha256:9ee204014a35c07fcc61b868db651464e0e326dc229fe7d9da74cdceb0615d16 |
| .github/actions/install-cog/action.yml | absent | sha256:55aa1910f0275e3b606c97c172af7e286b74e4b61e7006fd9ef2fb275b5e8261 |
| .github/actions/install-formatters/action.yml | absent | sha256:c08d3f0f6a0e2b31201dc84ccdd7e7f2d38ee7ae57609cc792f705af148b6c65 |
| .github/actions/install-task/action.yml | absent | sha256:0f11b62ae4c6e2219d6059e458df3a94058f260d0921991143fe34155adaa233 |
| .github/actions/setup/action.yml | 49fbd94dea0cd39f84f96ad3b95c5659c4875234 | sha256:a53a5827271bd08dd9350b0a26623aa3e066752c29ae9a4d9e2c4c89603efade |
| .github/release-app.manifest.json | 6e12946f33f56507a600d9b67b9d3dbb49264da2 | sha256:022f172af58d35d9c01759ea29af924a86ba816da53d0c44a45b5cfbad6f84cb |
| .github/renovate.json | abb0b32e11e89c134e59ad9d07548a3eed33c9b2 | sha256:d91a09a257331dee1bd76776bbbc0c26679382177cc7482001ae7f011fd7341d |
| .github/workflows/benchmark-check.yml | 4fa7254ff34a95f1b5df4f05fcdcf1cc75ca5a4b | sha256:6d66091c7fbb59e197f4a7500c50bbf14a8bd50139a422352f05ac045de47188 |
| .github/workflows/bootstrap-sandbox.yaml | b4c9b8bbbc7c0cf353674792d811f34245b87931 | sha256:a65fffe705a90fd6aaa925d5b7240f1026197beedd4603d4e4cd7d4303f76625 |
| .github/workflows/buf.yml | 9962e953f2fd111e8f1e5e8aac838df6bffd3181 | sha256:455eea4171e34b7f21ef284948993428044ce5678958c38cdd9afc625ebfcd01 |
| .github/workflows/ci-docs-skip.yaml | absent | sha256:22b7cdee7de625cec476d57effb04af5a0e6f52d249b05e7752460f8634b8a5b |
| .github/workflows/ci.yaml | 82fdc4ec98d0ac611868e25a110eeeadcfbe0a0d | sha256:a3ab54025ac98577902960120bd0913feaf17f541bdd178e73cbb5723ae44d96 |
| .github/workflows/commit-lint.yaml | 061700c495d91d548471cdf9fec1055cd5edd2cb | sha256:2b00a6d64aff5807f608c073a70e600633fdf312440bf2cb9ddc33ac13383415 |
| .github/workflows/deploy.yaml | 7bb2cd40c0b24b4a50f008a49f266ec39c487f7b | sha256:21ccfb1dc6ef8e2859c9d5c60fe1be33df5e3a9baed3e9ddeb26fbfb9d116c76 |
| .github/workflows/issue-gate.yaml | e7b97fc675d1b731b1a9fb3364c7c980b12de7de | sha256:444411626831c4759f3012d4b58ef26794db9427fed4014aacc0284a0a2a4915 |
| .github/workflows/nightly-soak.yml | baf88616115ce121328028256a94b7046422a674 | sha256:d04aad782ede08ccd186b377f004088a802e80d6163658309122d79601217c6e |
| .github/workflows/release-pr.yaml | 90b9c122bb237ff1e000e9ffd6f969c373c644fd | sha256:bad4e50144e6c7bba90705ec65d3b54327e0d02f10e348a4f5d6501e7318e4b4 |
| .github/workflows/release.yaml | 18aaf035715a91224211b2d48082766746ce4070 | sha256:507253730751e18b4816330d04105f2602c6630e75049c2878c679f4c56d98ab |
| .github/workflows/scripts-tests.yaml | 1eeebbd47d39ca79c439aec88471313966edc834 | sha256:c2bd16bd2f112173cb8f28ffdf96342305a8f70233396c2add909954b5e692b2 |
| .github/workflows/site.yml | 19866dbe3515438381bc02e83a12ccc4aa895239 | sha256:c460b8ffc0863a80666ce370db33c59032b38b1136588d6f51aa1b3ee5d86107 |
| .gitignore | 0de2cc0a7ff6c7334b4de58576bf70b997f516f0 | sha256:2dcaf21019de0ad3c5a28060b0dd083956f8fc524165389871a4ffaee8bed767 |
| .golangci.yaml | d1f71b0cd08cdd1d107b5e54b63fda494cee6115 | sha256:7f344e1496262d04221bf68ad449d658bf313c636896c1d3304228575e5b31ee |
| .goreleaser.yaml | f7ae69f283237a1442423287c2b1bb27a71b9265 | sha256:3b3c7c1cb5a1d2376a42d17eadc347d8c7bca7dcf4fd499a6b4b232e0153af0d |
| .licenserc.yaml | 1314b4e2293a10136d4fe603d80004a014d9b673 | sha256:277317725c8b6d7abeafb909fb5dc6d8210f22aa24380dff46522acd11f0785c |
| .mise/locks/npm-fission-ai-openspec/2.4.1/aube-lock.yaml | ec8139f2feafdd58c271131425afaf9315c63cc8 | sha256:28569c88d8e1b3edb6a57e180288a732ecd47f251ab1e107b9adb597185e3608 |
| .mise/locks/npm-fission-ai-openspec/2.4.1/package.json | 638b77ca9b6c3e7962f066aca90082bac2635ec6 | sha256:88ca9afab340a676b4efc2efb5e9301db8666d0c2bc37172af95d6dbfe9eb3c1 |
| .rumdl.toml | d4f15e7e03593a8f5e858a5d3eadf380e96eacc2 | sha256:cade9cf25ac2952136a8315d7bd3552aff24268aa09db801b2de886823561144 |
| .yamlfmt | f502bf6ad485a33289faa3554cbc31ee860d74ad | sha256:566fd75fa323518e02423369462d1a564c733068716eab46e76f9b2b6ae60377 |
| CHANGELOG.md | 4e60f6ab01b5645310ea4f0f387c1808a74a3d6f | sha256:12708c1e0ae7cdf06cbb078a61b05dd50e83ea75a2bf8cd83e4d0927c7e76070 |
| CLAUDE.md | 77a4504fd92e6035420952fd90429a8685fc7447 | sha256:faa86784a4c32213b43c66daa0ce1ceb676490a6c7a297a7e2f2741f5636eee6 |
| CONTRIBUTING.md | 2bbc2e92c971a3ae9bbfe3d7d55347af1e2ee76e | sha256:bd1bff10ea7526e61576a5c7b4baf2b473667143b67bc3e776562e24de0ce6b8 |
| Dockerfile | 5292d416c7073c1ff863df0ba48311019cb77172 | sha256:c63c9490a4de0741f3ca2e06704c5edc8cf3ab7db81d42777822e6242d8a4da2 |
| README.md | 87b15b4c55766396a7c8d3f9ddd8d683caf2f53b | sha256:fdd86d4cb2f237f541722b3d03c33d304978243c77fae05512c9a3af3e2fb5cc |
| Taskfile.yaml | absent | sha256:06403b4adeada1e19fbc6f0222f30af80b4c40d15075aed12a76472349e0d7e3 |
| buf.gen.docs.yaml | 4833a605c036a985e363d4d148dc46183cf4dd77 | sha256:98f4f471361a5101533bca9934e6a40e438310b59fb7ef9545604f5e6ef1f3c4 |
| buf.gen.internal.yaml | d619d8b4b936ea65017080ca7d2ccf3d0034a1e7 | sha256:f3ebbfc44fa2a9072eb483941535bf51bf10bc4e15bc15535ca3fc5b677cf666 |
| buf.gen.yaml | b30144e986126359bbe634aa4abce8d2bb4b8b0b | sha256:372ec4a1c12222baf42a29a430632b44aa0556aaa7af0bdfd5b30acc889fa3ad |
| buf.yaml | a0dd5ef71768dc66fcd1cd421332fb8054226fa3 | sha256:b6b7a1ccd5281ecbc6bc9f5d8b122ff821019c5d90761655f5ca9d8d175b5b58 |
| cmd/holomush-cutover/main.go | ce8f558c3b91e5ce10d303d7131baa2a44e48104 | sha256:a1489ae0198ea556e5925c645a3b2977a153387be6634af19f8965c7af5362c8 |
| cmd/holomush/core_topo_order_test.go | fcbdbcaef5c935be04f025b1749b3cb979bdbf4c | sha256:fc56c1300cb1b86d8679f756b7d2346b14f105327307932f80b2eb70e24d7e17 |
| cmd/internal/gen-confusables/main.go | dd38de14c5171a8b8b982557effe24a086b481f2 | sha256:ad7881c5078a7021ad20256f8f024eb88546d962865ee036baad621fcd14caae |
| cmd/inv-render/main.go | 30eabbebccb375a957179d2f6357cd619045f7b7 | sha256:b02a9dc36d7d27aa61bf95e994f7a5cdc1d3d2d82e8f005e717cf1357d192f60 |
| cmd/nats-floor-guard/main.go | 74aa303791735207e593199533c25e7c4dc6204e | sha256:9cc4709b93445acf723584f3cfccc6f44069b8cd9501fcc86b6e86ee34efbe11 |
| cog.toml | af148a325afad1ac28dcf08bf05e7855854c0b08 | sha256:148daab8f4a32d3bd735e1e49bed1ee3fc75fc82902290de13d76797aa34de97 |
| compose.e2e.cover.yaml | abdc36576e4daec0457bc56acbbfabb006a29605 | sha256:c9649a3d4a24cdf6e3ef9a1fbb811a403ce773aec1f60c312e4335d553e72562 |
| compose.e2e.yaml | e306e0353116208d6b624501b872dfc6284c90ba | sha256:136016b2f9868f55c7038e6cd273aa95eb9d6294f302e649b52318fc3a1abfb9 |
| compose.prod.yaml | 8d2464bd79b7a95c6ee8bc3f611d46e821caeba5 | sha256:2227d73ec63636598974357edcde0112ff02c5b83f98219fd74c4a0e8c728abf |
| compose.yaml | 197fd5038cda48aca89cca7f01a80d8f0a1f7663 | sha256:635e1c8ea0db9d1d195a2f42dd4682fa94bd00f6fbf20a3d3909f7642a7c3f4c |
| docker/postgres-backup/Dockerfile | 7b2fe4d2ccc28f9bc936e1516e809ad778ef9f59 | sha256:16b205d1d9539effe2d274995bf172423b26a802a0455ab3675ac98ad589b639 |
| docs/CLAUDE.md | c5a59367ef22b4374431792c43ab76c6ef9e6c86 | sha256:3ee1088eb027968c7e233cf093d1067ca3fc91dcd74863d37358894227d33214 |
| docs/adr/holomush-3rmph-source-release-narrative-from-roadmap-themes-and-bead-graph.md | 76b2885132e38f426da7e661d14546d650430c1a | sha256:0c278efcc8335c11db5dd5cabab12e873a011b81b087399c7f0cbd435bd10a7d |
| docs/adr/holomush-76rsl-release-workflow-dispatch-only.md | fd22bfb3bac4a0b167879f1d24ab517d51257e09 | sha256:0c278efcc8335c11db5dd5cabab12e873a011b81b087399c7f0cbd435bd10a7d |
| docs/adr/holomush-avxk7-release-narrative-via-session-claude-code-skill-not-ci-autom.md | 684a56c5fdbed1d4e1e26ff33b5bda24cc230102 | sha256:0c278efcc8335c11db5dd5cabab12e873a011b81b087399c7f0cbd435bd10a7d |
| docs/adr/holomush-i5145-reviewed-release-notes.md | 4758f3f75d53260cdc87689f917107b4d627d657 | sha256:496f3b9e849aea4bbdc7fdc10ca72ef15f28772e1052c6443940fedf05d244c1 |
| docs/adr/holomush-jfb9x-tag-only-release-drop-changelog.md | 54c0dcf6e51307ff00bc9dcd59245c5efd333045 | sha256:0c278efcc8335c11db5dd5cabab12e873a011b81b087399c7f0cbd435bd10a7d |
| docs/adr/holomush-x14mc-adopt-license-eye-markdown-licensing.md | ec7d82989b6c00f9639aa934f6b5493e3ef2d6f6 | sha256:674a90705e46e7db2da5244a064c86cac742fc2df3689cf1964a1d3bd552ec87 |
| docs/architecture/invariants.md | 1278ae1aef511fbd06469749ffc8a5aa2332556c | sha256:ae51d545dfdb51bf3075bd89e466eb787508eea8923f1099479aa306f7cb916c |
| docs/architecture/invariants.yaml | abe2729ef757db432e916cf8cef8ee03bc02703a | sha256:18742bbbad03d51f75d8a2f932212430c91e16513fe1887a70a067811d69dd1e |
| docs/reviews/arch-review/REVIEW-PROMPT.md | 0bc1bea27864c9e6d2caab25b81d6f4d0c441b2c | sha256:73d3d9512982fd2f7c2c4b337311c2309949c578a56f1d5d12aa1224bfb6fbd5 |
| docs/reviews/tooling-migration.md | 102031f98e90817cc707fea7b8989da80bd0d494 | sha256:4e12b54d1d727a07fd5490e73c6e86e611de8c033f97c3ffa7711c8d20b89965 |
| dprint.json | c2354c900defd28cf40634e0d2b59850f71b2789 | sha256:e6b45e36f9130b272a13274d5461b8795b68aa3af74fd8b0ac3d4c81f3d87589 |
| go.mod | e8de57173d5cd4a9d09dfc95a796d75ee1e8b0c8 | sha256:c0dfa7d20e108735f21f656f914c422e1f693402aec1a4783b6658587afb1b20 |
| go.sum | 8a20d88f4f4ee611a83f7ae3e63392f93476c9a2 | sha256:cb2c4d5eab6f9b77ab48e8a67da9e6c63ea30328553129f9b25f3406962d362c |
| go.tool-lint.mod | absent | sha256:4bd2f95f12f66ac0c643a4f9c3207e26b28cf05b77a0c254e827ff56ea3a4407 |
| go.tool-lint.sum | absent | sha256:fbc83e6250cc492295a5fa7350ef8a415c1d918ab326639606c4a0e4cbbc021f |
| go.tool.mod | absent | sha256:bd05f85e6b20fdfadc5cab0879e2515fb8705ef526821d95de5d7022a6706434 |
| go.tool.sum | absent | sha256:3d0989f1202e10427444d9bc0030ac62b7a8cde74d055fd4fe2e40d9b49dcbbc |
| gorules/go.mod | e71c78154ca64d82ae2b99a327f7f8968bc1b265 | sha256:e86859f09e456d5cc95390cfcd7c3413b237d09f436259f2819d75935112a4b0 |
| gorules/go.sum | 4b06eda60ec79e4ec6925e8c451e91090bca01e1 | sha256:5adc1ce245af28e3e553c43ddcc6029fc70b954702cb57c8b304aa907db59513 |
| hk.pkl | 984742eef8b3279d83cb321c9223759cf900c018 | sha256:d2ecf57046e60e6e59d12d269cd7034dd6899e24962049cda4cf4bbe591ac3e1 |
| internal/access/policy/attribute/character_test.go | 5538586f41f496a4c1239b15a47aae14baf87352 | sha256:a39b2d584a1b5c86786c08bef038a79ee65c332b756b382113a879f284834626 |
| internal/access/spec_amendments_test.go | absent | sha256:76c41d0b1cb48797bb903a7e56977dda7305b83da43b8f71d37186dd0cb56456 |
| internal/charname/doc.go | 2c5ff58e7a8b877387f56933887ac1689843bfc8 | sha256:e36d64d2e96a40dff3e4ef9e558c5a83430f43df3e4514637778a1e6ad324349 |
| internal/charname/version_test.go | 83335c21f32ffcd49bbf90296d1f1fe4db3b859a | sha256:ef1c1fc1963a3c82ddbad124a796e64119373ecc35c29e65a13a51b05abe38cc |
| internal/core/no_string_system_stamps_test.go | 06f3a0ae3ffecb052c8a87215474af04c7d5ff8b | sha256:1d7568d829b9303a8a1b16d508b2e08a4bc568ebb7d9965acbc2c5ed6b69aacc |
| internal/core/ulid.go | 8926afd68b91739df5ee05ed583d0936e512fa4d | sha256:820cffa9f9bb4e8004db2712886e96aea63e1a98a502508f5b8326713024c1b9 |
| internal/eventbus/consumer/consumer.go | ee3e6a43662495a40a07ef8f17f7b687c9f1df80 | sha256:8b86fd1697cec47cc29f048eda8a897f284c3b9663040f064b789eac80e534bb |
| internal/eventbus/crypto/dek/api_test.go | 4bf147958a6107446af92a9ffbf88cc7f3a4c487 | sha256:cd7d5b60bb6fbc5796aaa6e3bd1924655ee3db8aff0732cce947b13ae1254003 |
| internal/eventbus/crypto/dek/rekey.go | 58b6ffa95ea44df0343ae7b2678abc45bc902d2d | sha256:8d9e43799d869c85bc797eef23dd650482652181aea8aeec99f7eb6b1debf6db |
| internal/eventbus/crypto/dek/rekey_test.go | f49ab2b5cd9dd548b722c20390e6b0ee6b227f9d | sha256:344cc5551e1b05cebe377786c1fcdedd32c1b6b4dedf51e79b94f6917019a639 |
| internal/eventbus/crypto/invalidation/coordinator_send_test.go | 4ed24e24b4a9b083202367f9ca28220fb9d74bd0 | sha256:0705b09732550de17c6e56f3fe0efcd6b35413eba9789a0497101737e099ee5c |
| internal/eventbus/doc_consistency_test.go | absent | sha256:9d11d0385b10c218691445e1613810c4962909ca000b13958448436a627d37c0 |
| internal/eventbus/history/phase7_boundary_meta_test.go | absent | sha256:7052c2cc3915f7644ff3310fd5c28df45b6e581e5851cfab7dd789af344f1de8 |
| internal/eventbus/publisher_test.go | f0d18098f6656c357966221cc5306b5ad5414688 | sha256:a8daf235d65ee32a8594920ec137deab797d088cb5c59140a23d1f8be6bb3467 |
| internal/logging/sloglint_policy_test.go | b99d3fd643c9fb9575cf4899ab629a41e6ed309d | sha256:87396c9376b42a6fa233e5851efe773fd692732edd2522ac49fb45c98c13560d |
| internal/plugin/lua/host_test.go | c290941dc80d7a177f3a75437aecbf4ad3f9ac8b | sha256:3e29a6478a0b094c068137a57621ca82309b82f4fdae8f44a5ab3935039e0e27 |
| internal/plugin/luabridge/doc.go | 03d9ce721426946497cc2d9dbbb8a74549c95cd3 | sha256:c57b76b9b5129b004fd77bc3b809a8f98778e6920a0eb0c3746e30fb0b876f32 |
| internal/store/events_immutable_test.go | a8a1244613a284f4bc14723f4a7983f0cd260355 | sha256:e2ca10cf39b1e6ab0b1d194153793ba90e63bdff8bff38e759491bb12dc0a184 |
| internal/store/lint_meta_test.go | absent | sha256:ae305a8b8d692b88317e71a0f2c2cb012c5481b93dd4337ae878530e9b0cf39d |
| internal/store/migrations/000017_events_audit_envelope_rename.sql | ef9aeb4f1ecb61df9711241df9cae941019136a2 | sha256:ac009d37408d87bf739337d77b04713e0cad565ed9609d0acd9285fca52ca67e |
| internal/store/migrations/000020_create_admin_approvals.sql | 8e6030da40948b497195f197c6a29c9b0dec7975 | sha256:d739225b61e5ee2b6d8fbd64c29ceeb54d0c209d7059e9273558f6c6dd240c9d |
| internal/store/migrations_format_test.go | cf1e38151c60b9258bc541c6fb88e87d9f7885aa | sha256:c24b64d43e0d849ef216375984ca63d92cfa7138dbdd2251060b0416c733aff9 |
| internal/store/migrations_section_test.go | 7d7ef0d07e3072960845bce760c4cbaf27c082e2 | sha256:6557ae7637d2aa7782a3bd7c7770c5a27a747abe0c28616ff29d331d2347b610 |
| internal/store/spec_meta_test.go | absent | sha256:24df69d8be3565cfd75ec84a9d44702061cf8311fa4519b338d50a388258880e |
| internal/store/testhelpers_test.go | 80bbedd82b85fd9c7520c8bea22cc367bfafcf3a | sha256:bcc84b9c338553aa2a1be18139582d0b9e17246ec813107e42f63da38360e2fe |
| internal/telemetry/invariants_meta_test.go | absent | sha256:ace44ae5f99eb28addd6b4bbc6992b3a8448b8ccada6b93e5a65c5007dffe106 |
| internal/test/invariants/inv_p4_coverage_meta_test.go | absent | sha256:0c83b8896c9dca61b2c459105ee5eaa81c36bcc443703170bbd65b1ff9a9a1de |
| internal/test/invariants/inv_p5_coverage_meta_test.go | absent | sha256:1c465b83ddd25fa6868c3213454014bc9ca3d0432f880d2293c1b72b3000b1b1 |
| internal/testsupport/abactest/action_registration_internal_test.go | d89c1477cc265adadfce9848c68e2e2191a65061 | sha256:8bf67e0bb08371d8e23c7defaeaaedef10319c13f1d2204fe96aa8024ab89ecc |
| internal/testsupport/integrationtest/harness.go | 6ccf8a31f1a5defaca7adce54e2652ff806cd5f9 | sha256:3d1bfea845b22eb85428c748182972b366d3ec38b9785fbd1511e45fb1355385 |
| internal/testsupport/integrationtest/invariants_test.go | b1f2e33db71618bba74ae2ae70d67eea2dd6899c | sha256:1507fa4c59d36838d524be96f6f7a22641f2a783f1164c59c6ff157373dc2bdd |
| internal/testsupport/integrationtest/plugins.go | 6ff374f4115344b1d40bb8ad0f4035cc1857e914 | sha256:7c7432e20d643c069ca142ccd693fe867fb23e27fdbcd06062afc3c9bb232b6c |
| internal/testsupport/integrationtest/resilience_seams_test.go | 6c3a7672e18f0c20c316c110b45b49c922891684 | sha256:081c4adda38d0a6d00118254c1f78ca7d4f7b82525a9549ad67341ea653aba04 |
| internal/web/placeholder/index.html | 5e1db73351e37ab38cba669adc9fee038860be36 | sha256:9ff17689018b6bf10799f9e28658f8c01581b2e982aa16a7d0cf0bcdb9e3bfd6 |
| internal/web/static.go | 5ddaf85e4c799f83c44227da76e7818c16c5151c | sha256:95c1fb19ee82ae6e46d7caf1ad798b7149014c0353f7f60c62f09e4814b59a56 |
| internal/web/static_placeholder.go | 011925e8399163f797b694065e59f256aa386c2a | sha256:7d22d1e661afa8013d43a4e4eba7c927da7b5f78e4631e03a7eae71462d9fc1b |
| internal/web/static_realweb.go | d1fd3db37a128bfb6958720de0b0e363db0d88cd | sha256:1c5fa367eedcf55720c5ce6affefb9f732d372a59d01eefcb975fc1e3dbc376b |
| internal/web/static_test.go | b6c3c2240b5a6b0d6057f0ee029cc2e8551eaf33 | sha256:85666f73d1376ab54a1977fc8954882a2393cb3ecef351a0ed4fe877e04a100f |
| internal/world/postgres/outbox_store_test.go | 645962e42e33ca92b444030ffb8590c2bebae104 | sha256:d4d3dd7cc5e00a83cb5492b102ac75516dff41d636cb5d0e6d2ab5ece8d2df7c |
| internal/world/service_test.go | c4efb0ea2167294f8a76e4a389ac70a063be288d | sha256:a2b32ec2201a45ce8dd8f414fc10042650e9949dc30ad3d1542054674be5fd12 |
| internal/world/setup/relay_subsystem_test.go | 149ad0aed236ba8d700af85fc2940001f5535552 | sha256:3acbfdbed2af05852d52915ba3a0b39812cb37c934b11dfc99ce4a681ea700c3 |
| mise-tasks/change | 358177efd54b2769531fb4d0955b146386a7da3e | sha256:875e35d28f5b0d1c0e9fecb510277d8fe93bdf90d240829bb8a94320e0f3faa4 |
| mise-tasks/lint/access-migration | 4f5b42572e7c01c20112d3f4b1d6abd6c48840d4 | sha256:7a5948b17a396e1eabcbe56a0a5aa536fdf798fb80b023ab40412aacbfa67839 |
| mise-tasks/lint/no-timestamptz | 8b7fe474ac4c5c217774d3189c943daa1018da1a | sha256:582580ab613415cb489a098e916cfc487a430435835c75f0e0d80ef7b97cdca7 |
| mise-tasks/lint/no-unixnano-in-repos | de5b871bfe024deeb67180480f85fca8c9537a05 | sha256:292c6079b10ec17a347c2fd07ee6488181612df71cb068cb8dfc691ba6fc557c |
| mise-tasks/plugin/build/_default | 99645857fabced86a9dd9167f4aeb8c04458550d | sha256:47a7590eae1bf9d1da3f68eb25fb313674282548b70aa6c0a283d4e3dcc98129 |
| mise-tasks/plugin/validate | b1a8f5483e68bbfe91b1e5f2607995d972892dd7 | sha256:d1aee8b80b94d06f3184d6dbb1784d4bffb794088efbcb31ba151b8a62257b1c |
| mise-tasks/release/deploy | 794c8b1fdd6ae17f594fc4a5704641e135fa1a4e | sha256:55771c0892b2afec365b3e668954166786e116c858294a4321b6ac682c87a97d |
| mise-tasks/release/verify | 04b73caec8716543983fc9f40a6c5fb94148dac1 | sha256:9ddf05e4fb40d362989daab13f03767e49294862d34ed969437000127684f2c5 |
| mise-tasks/test/_default | b5eeaa00b7ce1134b6a6c27af3ce7477c1c988c9 | sha256:e004b97fb4c7df2d616a34183c4dd613f4fe5fea544403a9107cd752466f6737 |
| mise-tasks/test/e2e/_default | 86d78f757d83c99c178254774c62cfe820415825 | sha256:54ceaa988ec3bd9556a1c660d47b7617d3229d2b43d1e3876a799213a05687cb |
| mise-tasks/test/e2e/cover | 30c4b745985fee7ee9a6e9bec70cf6917ed625a9 | sha256:91aaa817ae42730d132388c5ab9c304ac6b43ec0a4f170659d61fd52d6eba2e1 |
| mise-tasks/test/int/_default | d23435d4b2e08075f276cacc2ab7dc43e2964d2e | sha256:b778bb5633b09f9143f2c2118c3c4e20b57eda9caa412c7d41ae02d86f447975 |
| mise-tasks/test/int/focus | afc946e7ffde1e355e9f176810fb53234496165f | sha256:9235d7970d6a5099e9883c73a17f28563d6685c27ef9c7d3f70c579c2c5f1d9d |
| mise-tasks/test/verbose | 77c83ad33a6b7c347594bbc23f4bf571ba9a406d | sha256:39654c75198b96c2d2e92a12510b773150c052ea1b56a48e0de3da66fd480339 |
| mise-tasks/workspace/new | e6bc3af379f11c5502f77bb58c742e311d9e6c8e | sha256:5a2ae7251607212d755ace20fd1162b6513fba5720ef3c69a873ad957a1559ce |
| mise.lock | d24d2f68c064d4ddb19ca37c4a3c3c753d4240af | sha256:d16384f6d29a17e6b37620eaca514f642a6ed7c3b62a44fef80923b4e5c82ffe |
| mise.toml | f125c0a213a0c9555f837d85ee0412ebddb459e7 | sha256:c7515b1db369a652f83104759d57a576a74c21119426c5191bcb5d5fbe115fc0 |
| openspec/changes/adopt-mise-and-hk/.openspec.yaml | 992c26162ed806d93bfced04185447083c7a4c96 | sha256:3d2f45796052fe299d356c0fa36cb225dcf7b6cfdd4858ef327f56582ad95b4d |
| openspec/changes/adopt-mise-and-hk/design.md | b0863995a007ac97a8c84717f7e3166652cc7730 | sha256:a3dce4fee48fee5e713f5c5fe49a5be24fd143317c334bb6c9794ff7fbccacc9 |
| openspec/changes/adopt-mise-and-hk/proposal.md | 54bd3c7685e60d731cb993b7a11e3f9130d34e5e | sha256:2f74faedac14b0d39e1bef7360c80bb82bfdfad5472ee3832b47686cecb55c8d |
| openspec/changes/adopt-mise-and-hk/specs/developer-toolchain/spec.md | 2df30aeb5d61e1d259c02e9b1068dc5d45f12da1 | sha256:8a0e2e44bd8f6f27476439ee5928ce0338fbbf675329e2ef7f84c2b5cc71a9db |
| openspec/changes/adopt-mise-and-hk/tasks.md | 5797ea4f2bbfaf5d0fec060696c0cb1b171f95fa | sha256:39defc52640dd316b5f7f3558461f55f2f4c212758153ba7814e4d48bf4245d4 |
| openspec/changes/archive/2026-12-22-overhaul-agent-setup/.openspec.yaml | 971c10762db83f980b6570456c51bb55526f161e | sha256:8b69e62a83ebb1068da2ddd78ffd4988295ec75e86852971893f27ed54194fd7 |
| openspec/changes/archive/2026-12-22-overhaul-agent-setup/design.md | 88e26cfd225461ddd07a02b967be098caa366645 | sha256:690ec606093d725f96dc78e16112f5e37a0b874f9e38cbfbe9cfe2161cd0b135 |
| openspec/changes/archive/2026-12-22-overhaul-agent-setup/proposal.md | bdc9e9a9d57a000c14006509e86898f4e723816e | sha256:ffa27f94be875858eaf1476a7c988aa0eae33961d9fd19b99eacc68ed926395a |
| openspec/changes/archive/2026-12-22-overhaul-agent-setup/tasks.md | 7aebca43151558e05a49990c01267f800fa5a410 | sha256:0220f9cf5660fa521add54c291fffa525aa660b78e44706969a1c938bcd6f059 |
| openspec/changes/archive/2026-12-22-trim-redundant-tests/.openspec.yaml | 992c26162ed806d93bfced04185447083c7a4c96 | sha256:3d2f45796052fe299d356c0fa36cb225dcf7b6cfdd4858ef327f56582ad95b4d |
| openspec/changes/archive/2026-12-22-trim-redundant-tests/design.md | 7ce3d5d0fb0d116b25e16598cdd4875e7ed2ef8d | sha256:ce7771b52174a793218a83aafc0c66b766cfc0644b399cf5e6e932369476a84b |
| openspec/changes/archive/2026-12-22-trim-redundant-tests/proposal.md | 8536839fe8a0b32e9f090f0133c06dbf43b91131 | sha256:d9e72d29a76fe5e52f02a8035f7405b45628fb25728ae647a67b17f660a87923 |
| openspec/changes/archive/2026-12-22-trim-redundant-tests/specs/verification-scope/spec.md | e49a7f1abd1aafdf42b85eb4cc01c533a39cbf04 | sha256:02ab4776b62704734a9c47a950efc776c1ac99841446e477ac4c548770279b49 |
| openspec/changes/archive/2026-12-22-trim-redundant-tests/tasks.md | 5884113c76fe6f3800f61e9c8bff660d534ae2a3 | sha256:3d378232f6d163c6753b01f49ed813d4e4ed27bc0f93f24fdbed2cd391a9a718 |
| openspec/changes/harden-release-and-deployment/.openspec.yaml | 992c26162ed806d93bfced04185447083c7a4c96 | sha256:3d2f45796052fe299d356c0fa36cb225dcf7b6cfdd4858ef327f56582ad95b4d |
| openspec/changes/harden-release-and-deployment/design.md | 883291096c7c46e6a1f3c84d2d391229f6da9a7e | sha256:b5145a751060a43946bdc1a850732e2bfcd722f42cafc9944f64d9ffb548ff15 |
| openspec/changes/harden-release-and-deployment/proposal.md | 14af5821f7f282a65f5662a3647920ad7cf46180 | sha256:79bdfaeedca2289a1c8ac69e8988cab1c4e7c46a7ad54497f9ff01d53fc1fb02 |
| openspec/changes/harden-release-and-deployment/specs/release-integrity/spec.md | 4eaaf1c56333b8acbfa3d49e2ebbc15b9a556c35 | sha256:103eb7e30b47412badc38e8383d9a1a9b6fea5df838b442e2e876e73b5e336bf |
| openspec/changes/harden-release-and-deployment/tasks.md | 1fb7e895534823ce8ef9e369ba5e69075cd3de28 | sha256:d0be8cabaf9af0a509e945c239edecd5dbefd79edf9df0bbb63331d5b444b5a3 |
| openspec/changes/replace-go-task-with-mise/.openspec.yaml | 992c26162ed806d93bfced04185447083c7a4c96 |  |
| openspec/changes/replace-go-task-with-mise/design.md | 2c7465522b38fcef14a77ebdec856154f619d8c9 |  |
| openspec/changes/replace-go-task-with-mise/proposal.md | a9761689fd1c9b563357ab6141fe4ab238b8afad |  |
| openspec/changes/replace-go-task-with-mise/specs/ci-docs-only-routing/spec.md | 9a551f4efdd278cf529dfbb743f9269f4b4ba948 |  |
| openspec/changes/replace-go-task-with-mise/specs/developer-commands/spec.md | b7fbcbc14dc21f742d5c0b85c5f8c0a4ccdba981 |  |
| openspec/changes/replace-go-task-with-mise/specs/invariant-registry/spec.md | 0647cba6704cd61ee2081a73e5acaad42dd816f9 |  |
| openspec/changes/replace-go-task-with-mise/tasks.md | sha256:67d0da087eb26a57ecae74b3d733399331bfa371cba10a8caa0a778acf539bd8 |  |
| openspec/config.yaml | ed030f8101c7ff6f7f24e5dfbdd88e0efa8a1c00 | sha256:526281f672bdeda2398880edc16349b46760da899a53d64a455b3d3227bf8e1a |
| openspec/review.json | absent |  |
| openspec/specs/verification-scope/spec.md | fd1fe91bf0d940d3f6dcbc35c88f0c965afcf636 | sha256:9133ce94ea171f82dd6ca7df5d81d70c7af42bd3a935cec9538a1d13570c44d3 |
| osv-scanner.toml | 871f6775687fd0fe791a4dcbc03535eacc68b2ac | sha256:1eebed8923f41c3e8d6b2bc5753a43574d2f8d0710f8edb3469325825ffa0767 |
| plugins/core-scenes/ops_events.go | 03e0037f1800a501cacaf79a8f01fa6cd90fca6c | sha256:c2c6ef7fd3be1ad84384bb75a8e3ae0f65fa13839f81edd9957308587fa41ec9 |
| plugins/core-scenes/service.go | ae41e8c866640934ba39177a49adbe16e2874654 | sha256:e35f1d1fe0988f18fcfffa4b772d6e65d9b76bf76ed1544a0db7470a9033d145 |
| scripts/README.md | a34bbf137f0f6d82d009e9432bf2699aad681aa5 | sha256:ab64fb69b15d8cfc933e790729ec292dd5aa9544c2da26ed17656c46c95012b7 |
| scripts/adr-doctor.sh | aa7cfd58557039a86588cdddbbd4dec956f10dfd | sha256:9791085eca379ad4f68782e8925820505d73bfe7e440dbf7194f180d4fb8ace6 |
| scripts/check-benchmark-regression.sh | 4251ff122f9960700a20eeceda50e7f09523f550 | sha256:87a9c8fa9fcff5446c47d398887b6df7bbbed7f4954c9f560e3cd987dee0ca47 |
| scripts/check-docs-ia.sh | 92a456c3556adb496671566127f6ddb9b9ab170b | sha256:e75bc0cfe3372ab282df0fdf4b6db87b864c542f33c285dcf3fc20686de99f2e |
| scripts/check-docs-quality.sh | absent | sha256:7ef772fb0216ff50fa04a21e1872526b3c55e28138b0a43764ef5ad2b9928b70 |
| scripts/codemod/README.md | f18ef2bb6d25df80975dcea584149ac81b156063 | sha256:fbc20058512438f78bd0d91dd740c30112c2704a95db28c6cc95f42b8e941f51 |
| scripts/codemod/probe-subject-param.yml | 383d9bf4337135dcdea5c414b390274b970a5423 | sha256:547246e52c21cf082aaf2e5f7289d1ca77ce546ab3d82802219555604fd745fd |
| scripts/codemod/world-caller-arg2-internal.yml | e8b43ce9ecb1d912923a0171f8db5543533cfae7 | sha256:986f9a676e6e1d71a417624d04a765d96f3b44ba1f8e791093f17494c66ea833 |
| scripts/codemod/world-caller-arg2.yml | 9b2da5551dd87a35f03cb63ee8a99aa6d3451d06 | sha256:986f9a676e6e1d71a417624d04a765d96f3b44ba1f8e791093f17494c66ea833 |
| scripts/codemod/world-caller-decl-internal.yml | 2048cfad7e54f70f0f8efca61c0c7a03c944846c | sha256:986f9a676e6e1d71a417624d04a765d96f3b44ba1f8e791093f17494c66ea833 |
| scripts/codemod/world-caller-decl.yml | 78f8037851d50f0a75eb5393eac7966d6fe5d924 | sha256:986f9a676e6e1d71a417624d04a765d96f3b44ba1f8e791093f17494c66ea833 |
| scripts/docs-paths-regex.sh | absent | sha256:550631b6e6e3874efb03a57af3536037e083cf590a1abc6cc4185bff8c323dc6 |
| scripts/e2e.sh | 215f66c9f4530122f93a84507ea994e4235d033a | sha256:17b74477dea3aa891f9c8432985cc10a05a8379d7ee06aa01279f9cc988194d3 |
| scripts/gate.py | 4b3110ac8c04d7336d934bd22694dc7cd0145c2b | sha256:2c69659d6b8040da393369775ff52652711966e44c802950f6db1315a0e5570e |
| scripts/gen-event-docs.sh | b5779fd25b7bcaf169e606366af6eafcaa1b6649 | sha256:fab1d56b4ad32633150c4d1c5ad1d7cf19dee0c278f62fce0b186b6037785a6a |
| scripts/git-main-repo.sh | 78f3c64dd804ce96790e38b5e7668cc102588cec | sha256:e30662571efc17a7fd71c6b55261064171f459372766d78cd2218bec7fdfc468 |
| scripts/lint-docs-paths-sync.sh | absent | sha256:0a48211e47cf7fbaebc7699a650311c1bcbd2dac0ea11639360d6e1e98f371ed |
| scripts/paths/DEPENDENCY_ONLY_PATHS | 74ed4ebae292dd45f4a7ff85987486462e400157 | sha256:09d17bedde42d13df37399a44a480fef14ffb022a15b239b60f5158c7bc166aa |
| scripts/paths/DOCS_ONLY_PATHS | d79385da75d8121e8db7360c70a3b07fc1319c11 | sha256:58095bea4ba9bf8c16da98d10abf39c0d0d3fccc489f2fd3123b5ea5e613dcaf |
| scripts/paths/REPO_CONFIG_ONLY_PATHS | e76de365886356c2919828087507e7ffc5f07576 | sha256:eb06d813583d06c3647e432e67830c499dcb8ffa51df8b73d18bbe3a9fce1332 |
| scripts/pr-gate-paths.sh | dfc69b38ae7299f6ddc0aaf07d4ec85f5bf9bcc7 | sha256:6d9047efb06bf0875b5249d71758a84143dd246c06c59a6b77ec9038e1aded48 |
| scripts/pyproject.toml | d09a3f5ee8fbcfa5f8ca6eee529d044cc8fd2b39 | sha256:fd9daa321211ecfb62242f910b1e517289eac7a287490afe8a9e7117adf836cc |
| scripts/release-pr.sh | 27ae277cb65b990dfb23cee9c702a6812e5a0cd7 | sha256:9c73f7dbca221eeeea13cbaac39cc21ef1f29afef4ab816916394582bdf8305d |
| scripts/release.py | 2cb58d0fe2e2fa750930d6517fb523336a313620 | sha256:364911e251a49adcb7050d25902ded9b08298904874816ec410a7c077376c6ee |
| scripts/smoke/cluster-smoke.sh | 12bfee77b4b5e8cca9e7d58aea5584be5f089923 | sha256:4bca2748a6b8e0b511ea0e7aa646fc79ec3da981ce35e5fa4a49fc46734bd473 |
| scripts/tests/Taskfile.test.yaml | absent | sha256:ab5bb3c1754664433cb1f62afd681bf616f5229425fce1923dc278ea815c574a |
| scripts/tests/claude-hooks.bats | 77f1e2bc738b171501ae52105549fd2486fa03ca | sha256:aec9796673f7114e3fbaa7a35efe04037925ea0ac7571faa5a21874fd8d1437e |
| scripts/tests/cog-release.bats | absent | sha256:e0acc932487751b63dc2ff28c7dfc7f0b85bc3dd76ddd4df8f03f734a42cb3ee |
| scripts/tests/conftest.py | 078443f1cd9790f06c8034f7a0d21bb138fce321 | sha256:a5800f062b1bef1020212a1076d3ab1cc43951a41cf95b85a789e74485addeeb |
| scripts/tests/docs-ia.bats | a3fefdd21d5d20c36558dc2343814140e9b95c3d | sha256:4f82b21a2f443c20f76bbb237828bbfe6326e7c6c74697c8f8d21441c91bdd5c |
| scripts/tests/docs-paths-regex.bats | absent | sha256:4f06e95223747883f38b78104963494bb2c44dafefeed5a66ba92fc92db6c297 |
| scripts/tests/docs-quality.bats | absent | sha256:f35fc7e8736629d3e83826263d8b2854acb0d8c2d77703ac8211dc0598d14120 |
| scripts/tests/e2e-script.bats | 41b74aba190b89cab1d92a6fe9b36f38f95e6ab5 | sha256:f38f1973bbeacd088f61ce6bdeabf5bd40a637b88dba221d7c11d758ca762401 |
| scripts/tests/fixtures/sp2-slug-map.tsv | absent | sha256:5ded5b017dcbf8411123dfc95de5997e0cd6e5b3b29e2abd82a7b353dc1126ee |
| scripts/tests/generate-ebnf-check.bats | 3240eecef4b478e2df3c6df294c46c8149de1e45 | sha256:2c75688b3d9571e57f5d1f04a219dcc16ce0834b868d0ff60826a4d077e70d3e |
| scripts/tests/license-eye.bats | absent | sha256:72afa9c980a0e90a9afa0c1e644bc045c7a1999e85778bd3bdc3c4c2b0e9b567 |
| scripts/tests/lint-docs-paths-sync.bats | absent | sha256:487c46237b7a2e423bed5524e0cccbfc3f9d07ce0530726c0dc4fab54fd95961 |
| scripts/tests/local-commands.bats | ca0880fbb0a2ebb44d22292204f691d65a1eb1fd | sha256:054b793b0c4b89b7128182eb29e7cce038e25fcc2ff8fe12d03b2e035960c74b |
| scripts/tests/no-lefthook-refs.bats | absent | sha256:78e4252539cfd88298cb6a27ae025d2755ad410fd3e6ac942c10ae7d567c43c6 |
| scripts/tests/pr-gate-paths.bats | a50c15e7890278f0758794a526a8d9e83710ab39 | sha256:12b88516a9ec11c64a2610f24554e0464e94f65ca5d7e4e9f1d44cdb75f1c2fe |
| scripts/tests/pr-prep-docs-detection.bats | absent | sha256:2b62208fb87262a11dbd268876ba114ff04cd7d9bf638116d27c5eabbe1ffca9 |
| scripts/tests/pr-prep-lock-helpers.bash | absent | sha256:82df3e83410a1712cda1aa28f018778bc96418dee38b05236dbe74463b419849 |
| scripts/tests/pr-prep-lock.bats | absent | sha256:92981ef4f0db5fd8c6409be13c2972b3f3960c74e0845e77299a73811777955c |
| scripts/tests/support.py | b8161949b6c4fc9eab4f37cc6c6153e2d32aabc9 | sha256:66774005cf418deca67e1bd663e293bec192be5d58f5671221616526d7b2b4e4 |
| scripts/tests/test_ci_setup.py | a507fb2b65e0e78c6f31372f5ebdd117a6aaf493 | sha256:ffa275fc81f9ed5b40dac4ebdb6928f988699fdcef69bdb918a4b93be1a68db8 |
| scripts/tests/test_deploy_workflows.py | d345bc9d042a2a1f8951321c0493afc49b86df78 | sha256:f50b1d39855b37e72ccdc685d56415914466ffd8c4b8de65df91a541182dea03 |
| scripts/tests/test_gate.py | 6eceea9d5f0884320592df419297b8d7f5787e2a | sha256:ea7039389098e3162e54db20edcac9f48cd2c0ca7bc011e33782ce9531486591 |
| scripts/tests/test_release.py | 705142d02417500c2af40857ae9862ba6265d6df | sha256:c746232d07efbd2ab132b709d29e0068b4ef76cdc9758e9543d3d1fef5de7148 |
| scripts/tests/test_release_pr.py | fc23aa9204601443d2efeb4a686c2ebcf8963677 | sha256:107ab51fe3c87a20f68b1c651f7f8f2397f4e198d87e823d80aa74db92ee6852 |
| scripts/tests/test_tracking_audit.py | 280d7848232e3911eaec63974b6599158756a9eb | sha256:17c5039630392cd227695aade43d092770e3f788d73daf371ed4488d817bbe5b |
| site/.rumdl.toml | fb9ca46c410c0f5981ae3e63c9e79da02190a99e | sha256:f92bcc9021fef4fca328916d5f4ae5f517b5e887ccada7e22c87755a6aaf3386 |
| site/CLAUDE.md | 52bb64332e54c008940528920d35364508d64e43 | sha256:c0514ceedf549a5a181780c739d3e6865b01fcbf047a135cd4eb7af28de38a5f |
| site/src/content/docs/contributing/explanation/gateway-boundary.md | 8daa3a34715900382a91c2ec62cf753932fe5e4f | sha256:28b1a502ce150398c309593c42b8c12d71e790b8633bff021aa94ba2febdb83e |
| site/src/content/docs/contributing/explanation/integration-test-harness.md | e2ad1408c7db590b2e1f43f0625b539d756c932e | sha256:c781907771b7516ac33658a1b42aec3e9520e80178939f92367000119c005ca0 |
| site/src/content/docs/contributing/how-to/database-migrations.md | d3148ff900f9119d082cd410a20d86efa89bba34 | sha256:fc47efbde7e4e9006bb76741fff29d434466896b1ec8d3fe40f8f90972ec8700 |
| site/src/content/docs/contributing/how-to/integration-tests.md | c11a09f12d6e914f843513d8658fb572c3fd2a53 | sha256:1002a52829e617aba12314eb264fe549d90da64543d587c78b2df581d064401b |
| site/src/content/docs/contributing/how-to/pr-guide.md | 30d9d734e2bd66ffd0dd6e7aa6d743bf2f26ab49 | sha256:ecb261e735125e6fef704031bfbbdcf12e83d1071f9bc3d81ba0d9372596aeb0 |
| site/src/content/docs/contributing/how-to/pr-prep.md | 82576ac7f7845ba2de00d51ccb99fd8d46e9c2a4 | sha256:6e7157f566e52fcf2b0bdc2d6d176c5e29b25898d619574e1c8be131ee9aa64c |
| site/src/content/docs/contributing/how-to/proto-doc-comments.md | 6d8fbf187151079630454ad3615565695f40f25a | sha256:065c016090f5c8ed64d1312b668e93e4e02aed8c7c2c3fbc20842ef4b7e9197e |
| site/src/content/docs/contributing/how-to/quarantine.md | 0998b2ea7256158e84c44c05c6613dc96702c84d | sha256:919ebbce10cbaea56502726b52fe82232adad620267521bf9b38843f16308903 |
| site/src/content/docs/contributing/how-to/releases.md | f81bd41eb92dbefc114cdbdee68d717902598230 | sha256:840336284687911188dd077362b1eeb3b702c96a400d34cdec276aea5b71a8ff |
| site/src/content/docs/contributing/how-to/sessions.md | 59bc26349b9fc73eef9e0bf340c2007e5cbb5030 | sha256:b50e746cdecaadcd14693424650707d9bfbe58c596683ddb26869b41f34643b2 |
| site/src/content/docs/contributing/index.mdx | c2db57d45234edc5a5fed71973b5e20a20f12f23 | sha256:4aa9a77aab9ba711455f0583b207aaea37689a73e872fe5dad0060465c6f6092 |
| site/src/content/docs/contributing/reference/coding-standards.md | 3b18eb989c1f33b220e24a923380abcdb231da0c | sha256:03170b82e4d7d54b0231ab60201fe9525fd2f21a499bfebef1c5e8bd3dd4eff7 |
| site/src/content/docs/contributing/reference/integration-test-harness.md | 43c82978497442d4151a6cc41461a929156270a5 | sha256:530b93ea144e9342f799787f39152695f8320facc143ea60e9ce10ff958964b9 |
| site/src/content/docs/extending/explanation/substrate-invariants.md | 268531f57fcfc5576469f4e7918e1cf6b44e2d7f | sha256:eeb9e7acf537318321d700e6b0da4e6e54fab4b98d6c0063d5af346e97a34b39 |
| site/src/content/docs/extending/how-to/event-sensitivity.md | 6de287c272bbf6359b974cb57e74df22f61618cd | sha256:1a26adf2d7ce2420b2c1ba4d0421c66a6761bcd94e800e6eda2d7b29b0e430e5 |
| site/src/content/docs/extending/how-to/lua-editor-setup.md | 4042672a6707322fd20e41be88f8e8fb99e5383a | sha256:f6ab299663fbcc72beb0c754f2fc27d03831897f6856e653362ded8dc3b8c32e |
| site/src/content/docs/extending/tutorials/binary-plugins.md | 344b1485add218eb4982ef41bec0db447f0cefe1 | sha256:a6b1f7aeec8334ea97c75abf30036b9122f707f152ff57a1d1e14e033966f39d |
| site/src/content/docs/operating/how-to/deploy/installation.md | 405df405b92c45672874ba11d064a45f22c0593f | sha256:3d3a52ef08d3e44fa98ae501ed6fb198d61cb7dcd06dbe71acd1d5084d5d0cc7 |
| site/src/content/docs/operating/how-to/deploy/verifying-releases.md | ecd7536b1f670eb7af51869b66ed6ed76f8880fb | sha256:2f1b4c976ad5d11d96ae8f36707e0d722da67fdfb4da9ccb77d68d4a902b6a46 |
| site/src/content/docs/operating/how-to/sandbox/sandbox-operations.md | 1b59e16e6e0da184e70662696bef9692cbecd94a | sha256:1fb65bae524cb82db2b781fef0af616cd3bf4062e20dc3b8e1e45919a1de1bc9 |
| site/src/content/docs/operating/how-to/sandbox/sandbox-restore.md | 1efd379e9f7b6e7d5c6ccd61829996820eeea98d | sha256:8112cc9c0a80fe1c7546e3069593830e3c3d5fa692d9d117a56bddda442577da |
| site/src/content/docs/operating/how-to/sentry.md | ab43466cbb10fe6e4720ee2570472736e4b4a197 | sha256:1ddc6ca29c3a17bde07a61d304b9e07c92ec3b2df1a4ed36c677268f12b12aec |
| site/src/content/docs/reference/events.md | f719922fbf3ad9aaed17bbda4094d9b634d9cb05 | sha256:ec14e9efaaea5130184fb5b3be8268aea63e511284b3915b8fc318a81d6bf965 |
| site/src/content/docs/reference/index.mdx | d47ae5b01ee86c03df24d9587661575f687dc092 | sha256:0ed7970ed542b2b4a0e18d890b93017f71f3f8773ed8edafa8a9ea3768e140e6 |
| site/src/content/docs/releases/index.mdx | 877c27501a664ff053bbf7a35370835d75f57d2b | sha256:af0e288ab3d187dad25d6f42001fa82ddca00094b612c4370dd3d84356036b28 |
| test/integration/crypto/harness_test.go | absent | sha256:97951467156039c705d452141844234b611f4544ecdd748a8bfbe965cd2809dc |
| test/integration/eventbus_e2e/soak_test.go | 173045b06de320290b641a80f6211eb019c6d2bb | sha256:e22d8238ff84bffab1817d1ae62995cfbdc50ec02c9fcd0d5006f4a6b7ec0f94 |
| test/integration/eventbus_external/external_boot_test.go | 0b3cbf61ff4765408dddd2c5b3f231fda04f180c | sha256:01f98fe22a0cf329f75511faf2ab6fa0a6fa845957f7e3ac9b31bf57fda4fa31 |
| test/integration/eventbus_external/scopecheck_test.go | 80c81b851c2f01b5aa1ed29f15d14bf58d486700 | sha256:6e11732b30d3174316540e16f5ec4fdf5eca5618a7506643b0994e173ddcc354 |
| test/integration/plugin/abac_widget_test.go | 8bba2a995c3df4091dc1e7f5e989f306b6ac78e7 | sha256:91ece029c23eabf20e2a5961bf877c2a28d3ccde8c52137312fbf313817a9910 |
| test/integration/plugin/binary_plugin_test.go | e9a2a2f9b800670e330cec742631fcc05b4a5e18 | sha256:8d8303fa573626a94c72bca5c31c09c3b6283c04a41fc644e9dd01b33763f103 |
| test/integration/plugin/schema_isolation_test.go | 813a907b3cb09afbb4d4c10b9eab94eeef9a1596 | sha256:14400d82084784e2068f7c7cdd116eafed7d16adce4544c4241bbc9d603940aa |
| test/integration/resilience/chaos_helpers_test.go | dac15b6ced71a4df5e4de890d7abb0a57670a84f | sha256:782fe22a741254963001bba4be5b36545effc92b90c40e86778f3416ed2597f6 |
| test/integration/resilience/resilience_suite_test.go | 5ff08ac14d269229a15179fad266cf2c03fedf8e | sha256:f2c7b675dc40af30c08293266113cbaaf65167f86e0745835b58602b43ae0577 |
| test/integration/scenes/focus_routed_input_test.go | c1e258df6b65bdc1d7fb0993980b0f184cb47196 | sha256:a3ea2279ef797c21d97121f7b461d4bcc7eb0eafbc8b82d24e61f9fa1b5a4a65 |
| test/meta/ace_naming_registry_test.go | absent | sha256:463e346fc88d546e87c34f788d132e847579ac1a42a83625440d135d87363415 |
| test/meta/admin_character_message_role_fence_test.go | 4964ffde18a91475cdc8fda8278c1c96b7e6614c | sha256:55da6092539060a3d4c64e9cf3bcd87ba8850cb4b17f3fae87f90c853847cd00 |
| test/meta/character_name_admission_test.go | b71894efc4d0d4cc3bec898c709cec9d86a403ce | sha256:1032ef5ae9dd80f875033e25521f2e2fdcab9c503116136e6fb1d7536d6a9de4 |
| test/meta/characteraccess_routing_census_test.go | c079f8f0a41b197a3c524a33678bc6811bb84e09 | sha256:b47d5d19b67df91d92dfb9b9f857f5ea72ab4b2443322dc78f920569c4303e03 |
| test/meta/ci_required_jobs_test.go | absent | sha256:12a5a17e8e9cd65b2da1a69882ac3eac8a161989f45b751cc6f30d5cd26a1cb1 |
| test/meta/codegen_stale_diff_gate_test.go | 423c0a67cdc8874ce7a38bee3865a22967cdad09 | sha256:43e3ee91a83118ca0a37caadde8e712c27e251e71ea9523bb3447000285c0345 |
| test/meta/depguard_config_test.go | b12e0f68196ae59b26bd4042ba8150c400223d53 | sha256:d2d94f3dbb6e99157ad82c574242b07f91774fb3ffde02d4571eb2242167d4e6 |
| test/meta/grpc_api_coverage_test.go | f92aad7770bba835557384f399ba8532729b71de | sha256:c743db6e908e292dcdfcf1f674fc5a87d3377189aec771dc3b08c1b8eec116d3 |
| test/meta/invariant_registry_test.go | 91a1e2173f0058990d5390ea48b253944993694f | sha256:8a0b9b68d412fca2780c1f22d6bb3c2b7bda5ccbfa9a984dbf0d7392710bde01 |
| test/meta/liveness_invariants_test.go | absent | sha256:801e681014d3248a7ef725ded30f5ef2ae6742e574f00ea8cf848dad9a68822e |
| test/meta/meta_helpers_test.go | 5908f3a684eae12961debab5542ce904b2f5f2a6 | sha256:b82156b87c91454fd403f5032880a99821e65c71e374bef8bae372991dfc75b8 |
| test/meta/phase8_decomposition_test.go | 00adcf4c17e3a2fab8e9cbd6e1727fe057986fb9 | sha256:202d9c4fbec258596a3b2fad746b4502e8e574c60131f2be048a365e05583533 |
| test/meta/plugin_policy_action_gate_test.go | c8e7d1ed457cc4c2e87a295599f47158a9daae9b | sha256:3fe6f69331586e1398edbe56694b5759f1f00deacf96d2b2ee60e50e49c87cc3 |
| test/meta/pr_prep_fast_lane_test.go | absent | sha256:f06634d07d752c5432caf0e41d64394fe446e1745966cea8304d6d4ea67fb780 |
| test/meta/proto_doc_comments_test.go | 1ae24bb1db0d32d60e4462c33f83afd258e6e314 | sha256:a82ef89ed70ad17fd356d05804d3ffa82c7e6e66f6ed5c5cd9926372a559f2eb |
| test/meta/session_matrix_registry_test.go | absent | sha256:7185589563fdbb9efc56a3cc20a3ea8e699fa744d20a5b44352351bc3ec9c55f |
| test/meta/tooling_no_mandatory_int_test.go | absent | sha256:f46ee4f882e54867d5be6fda4d6de7b25b191b298d8ac158f27e6100df640bea |
| test/meta/web_phone_band_breakpoint_census_test.go | 1fdbd752713ec19464582a6d93ca479258fe096e | sha256:08162e9b233c4afed8cffa5309ec88fded54d07ed34fe1d7c7e5c746994fd34d |
| test/meta/world_model_doc_claim_test.go | absent | sha256:3de817c6dac5f82dbb101f6a7a15cff4a63c58469f818dc6a2ea535f69e659e5 |
| test/meta/world_sql_fence_test.go | ae527ecd6067a153671eb7bbe9f87ab568bdae41 | sha256:9d0970471668f0e27c6b76e3cfb8a9477411c91f521ec66f6553cfc69c3c9c83 |
| test/quarantine.yaml | 0a0aa7e9c872c75719763a8eb4f9be6a7e2f2f3c | sha256:56185dafa60b67992c649e7f4a97e6ab073fe0bf518f1429ce9347feadf1ff99 |
| web/buf.gen.yaml | 86895a1e0186d71c4438b83404e86698f07e21de | sha256:cb7b574209c93c53dd63cadb4deac91d91a289dc85aabb8f1761beb0ad078ab3 |
| web/e2e/landing.spec.ts | 5a5592e9ce8842952fcfb5326a625f179f896806 | sha256:0edadb651504f344f70f9ce4b64888f48a9912bd91d16cec2d5a2c7b9b46735d |
| web/package.json | 5fc83c4dc19d0b9de68d4ccbd216966e61314697 | sha256:db31606c13d461121d1cf365a0036af00c3f652c1bb084bbf79888c28ac607bf |
| web/pnpm-lock.yaml | da1a73e19d309df7b87e4ea0ac8f96a277186588 | sha256:37a81e5afbbc0e7f0992877ed45ad48fb42683124871d84cb2ebfc59ee9d7f1a |
| web/src/lib/comm/seam-guard.test.ts | absent | sha256:1eb15ee3494d915338fe0669e747b6e12941bdbb942f5c6c3eb4ce22f9f828ac |
| web/src/lib/components/admin/EditCharacterSheet.svelte | dca17fcdd4c1b65a28f46b076f65e2d17f1ddf6f | sha256:561ae7220bcd63d52c81b5c650079fd0f86f523078c39a8c5c1271567b84449e |
| web/src/lib/stores/themeStore.test.ts | fd5389d716c65865eca9097d118605f57e28a07f | sha256:8bea7ad160d713cb93e8aec0500dbc68181392b4226e59a8e7211f14391cb95d |
